package projects

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/knnedy/nexusql/internal/db"
)

var (
	ErrProjectNotFound = errors.New("project not found")
	ErrProjectExists   = errors.New("project with that name already exists")
)

type Project struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	URI          string          `json:"uri"`
	Provider     db.ProviderKind `json:"provider"`
	CreatedAt    time.Time       `json:"createdAt"`
	LastOpenedAt time.Time       `json:"lastOpenedAt"`
}

type store struct {
	mu       sync.Mutex
	projects map[string]*Project
	path     string
}

type Store interface {
	List() []*Project
	Get(id string) (*Project, error)
	Create(name, uri string, provider db.ProviderKind) (*Project, error)
	Rename(id, name string) error
	Delete(id string) error
	Touch(id string) error
}

func NewStore() (Store, error) {
	dir, err := nexusqlDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, "projects.json")

	s := &store{
		projects: make(map[string]*Project),
		path:     path,
	}

	if err := s.load(); err != nil {
		return nil, fmt.Errorf("load projects: %w", err)
	}

	return s, nil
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

	if err := s.persist(); err != nil {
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

	if _, ok := s.projects[id]; !ok {
		return ErrProjectNotFound
	}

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

	var list []*Project
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}

	fresh := make(map[string]*Project, len(list))
	for _, p := range list {
		fresh[p.ID] = p
	}
	s.projects = fresh
	return nil
}

// refresh rereads the file, since another NexusQL may have saved since; on a read
// error the last good list stands. Call with s.mu held for writing.
func (s *store) refresh() { _ = s.load() }

func (s *store) persist() error {
	list := make([]*Project, 0, len(s.projects))
	for _, p := range s.projects {
		list = append(list, p)
	}

	data, err := json.MarshalIndent(list, "", "  ")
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
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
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
