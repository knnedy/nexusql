package projects

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/knnedy/nexusql/internal/db"
)

var (
	ErrProjectNotFound = errors.New("project not found")
	ErrProjectExists   = errors.New("project with that name already exists")
	ErrNoSecret        = errors.New("no saved secret")
)

// Secrets is the OS keychain: whole connection strings filed by project ID.
type Secrets interface {
	Get(id string) (string, error) // ErrNoSecret when nothing is filed
	Set(id, uri string) error
	Delete(id string) error
}

// PasswordPlace says where saved passwords live.
type PasswordPlace string

const (
	InKeychain PasswordPlace = "keychain"
	InFile     PasswordPlace = "file" // no keychain answered, or it refused a write
)

type Project struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	URI          string          `json:"uri"`
	Provider     db.ProviderKind `json:"provider"`
	CreatedAt    time.Time       `json:"createdAt"`
	LastOpenedAt time.Time       `json:"lastOpenedAt"`
	// Secret is "keychain" when the file holds the URI redacted and the keychain the whole of it.
	Secret string `json:"secret,omitempty"`
}

// formatVersion is the projects.json format this build writes: {"version": 1, "projects": [...]}.
// 0.x wrote a bare list, which it still reads.
const formatVersion = 1

// ErrNewerFormat: a newer NexusQL wrote projects.json in a format this one does not know, so it
// is not overwritten.
var ErrNewerFormat = errors.New("projects.json was saved by a newer NexusQL; update this one with `nexusql update`")

type projectsFile struct {
	Version  int        `json:"version"`
	Projects []*Project `json:"projects"`
}

type store struct {
	newer    bool // the file on disk is in a newer format: never write it
	mu       sync.Mutex
	projects map[string]*Project
	path     string
	secrets  Secrets           // nil: passwords stay in the file
	cache    map[string]string // URIs read from the keychain, so each is read once a run
}

type Store interface {
	List() []*Project
	Get(id string) (*Project, error)
	Create(name, uri string, provider db.ProviderKind) (*Project, error)
	Rename(id, name string) error
	Delete(id string) error
	Touch(id string) error
	PasswordsIn() PasswordPlace
}

// NewStore opens ~/.nexusql/projects.json. With secrets, passwords go to the keychain and
// any saved in the file move there; nil, or a keychain that does not answer, keeps them in the file.
func NewStore(secrets Secrets) (Store, error) {
	dir, err := nexusqlDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, "projects.json")

	s := &store{
		projects: make(map[string]*Project),
		path:     path,
		cache:    make(map[string]string),
	}
	if secrets != nil {
		if _, err := secrets.Get("availability-check"); err == nil || errors.Is(err, ErrNoSecret) {
			s.secrets = secrets
		}
	}

	if err := s.load(); err != nil {
		return nil, fmt.Errorf("load projects: %w", err)
	}
	if err := s.moveSecrets(); err != nil {
		return nil, fmt.Errorf("move passwords to the keychain: %w", err)
	}

	return s, nil
}

// moveSecrets files passwords saved in the file in the keychain, then drops them from the file.
func (s *store) moveSecrets() error {
	moved := false
	for _, p := range s.projects {
		if p.Secret == "" && s.file(p) {
			moved = true
		}
	}
	if !moved {
		return nil
	}
	return s.persist()
}

// file puts p's URI in the keychain when it holds a password; a refused write turns the
// keychain off for this run. Reports whether p moved there.
func (s *store) file(p *Project) bool {
	if s.secrets == nil || db.RedactURI(p.URI) == p.URI {
		return false
	}
	if err := s.secrets.Set(p.ID, p.URI); err != nil {
		s.secrets = nil
		return false
	}
	p.Secret = string(InKeychain)
	s.cache[p.ID] = p.URI
	return true
}

func (s *store) PasswordsIn() PasswordPlace {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.secrets == nil {
		return InFile
	}
	return InKeychain
}

func (s *store) List() []*Project {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()

	list := make([]*Project, 0, len(s.projects))
	for _, p := range s.projects {
		list = append(list, p)
	}

	return list
}

func (s *store) Get(id string) (*Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()

	p, ok := s.projects[id]
	if !ok {
		return nil, ErrProjectNotFound
	}
	return p, nil
}

func (s *store) Create(name, uri string, provider db.ProviderKind) (*Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()

	for _, p := range s.projects {
		if p.Name == name {
			return nil, ErrProjectExists
		}
	}

	id := generateID()
	now := time.Now().UTC().Truncate(time.Millisecond)

	p := &Project{
		ID:           id,
		Name:         name,
		URI:          uri,
		Provider:     provider,
		CreatedAt:    now,
		LastOpenedAt: now,
	}

	s.projects[id] = p
	s.file(p)

	if err := s.persist(); err != nil {
		if p.Secret != "" {
			_ = s.secrets.Delete(id)
			delete(s.cache, id)
		}
		delete(s.projects, id)
		return nil, fmt.Errorf("persist project: %w", err)
	}

	return p, nil
}

func (s *store) Rename(id, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()

	p, ok := s.projects[id]
	if !ok {
		return ErrProjectNotFound
	}

	p.Name = name

	if err := s.persist(); err != nil {
		return fmt.Errorf("persist rename: %w", err)
	}

	return nil
}

func (s *store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()

	p, ok := s.projects[id]
	if !ok {
		return ErrProjectNotFound
	}
	if p.Secret != "" && s.secrets != nil {
		_ = s.secrets.Delete(id)
	}
	delete(s.cache, id)

	delete(s.projects, id)

	if err := s.persist(); err != nil {
		return fmt.Errorf("persist after delete: %w", err)
	}

	return nil
}

func (s *store) Touch(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()

	p, ok := s.projects[id]
	if !ok {
		return ErrProjectNotFound
	}

	p.LastOpenedAt = time.Now().UTC().Truncate(time.Millisecond)

	if err := s.persist(); err != nil {
		return fmt.Errorf("persist touch: %w", err)
	}

	return nil
}

func (s *store) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.projects = make(map[string]*Project)
		return nil
	}
	if err != nil {
		return err
	}

	var file projectsFile
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '[' {
		err = json.Unmarshal(data, &file.Projects) // 0.x: a bare list
	} else {
		err = json.Unmarshal(data, &file)
	}
	if err != nil {
		return err
	}
	if s.newer = file.Version > formatVersion; s.newer {
		return fmt.Errorf("%w (format %d; this one knows %d)", ErrNewerFormat, file.Version, formatVersion)
	}
	list := file.Projects

	fresh := make(map[string]*Project, len(list))
	for _, p := range list {
		if p.Secret != "" {
			p.URI = s.secretURI(p)
		}
		fresh[p.ID] = p
	}
	s.projects = fresh
	return nil
}

// secretURI is p's whole URI from the keychain (read once a run), or the file's redacted one.
func (s *store) secretURI(p *Project) string {
	if uri, ok := s.cache[p.ID]; ok {
		return uri
	}
	if s.secrets == nil {
		return p.URI
	}
	uri, err := s.secrets.Get(p.ID)
	if err != nil {
		return p.URI
	}
	s.cache[p.ID] = uri
	return uri
}

// refresh rereads the file, since another NexusQL may have saved since; on a read
// error the last good list stands. Call with s.mu held for writing.
func (s *store) refresh() { _ = s.load() }

func (s *store) persist() error {
	if s.newer {
		return ErrNewerFormat
	}
	list := make([]Project, 0, len(s.projects))
	for _, p := range s.projects {
		saved := *p
		if saved.Secret != "" {
			saved.URI = db.RedactURI(p.URI)
		}
		list = append(list, saved)
	}

	data, err := json.MarshalIndent(struct {
		Version  int       `json:"version"`
		Projects []Project `json:"projects"`
	}{formatVersion, list}, "", "  ")
	if err != nil {
		return err
	}

	return writeAtomic(s.path, data)
}

// writeAtomic replaces path with data through a synced side file and a rename, so
// readers and a crash mid-save see the old file or the new one, never a partial one.
func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".projects-*.tmp") // created 0600
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = replace(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// replace renames from over to. On Windows a reader holding to open denies the rename
// for a moment, so it retries for up to a second.
func replace(from, to string) error {
	err := os.Rename(from, to)
	for i := 0; i < 50 && err != nil && runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission); i++ {
		time.Sleep(20 * time.Millisecond)
		err = os.Rename(from, to)
	}
	return err
}

func nexusqlDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}

	dir := filepath.Join(home, ".nexusql")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("create .nexusql dir: %w", err)
	}

	return dir, nil
}

func generateID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b)
}
