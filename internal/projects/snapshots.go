package projects

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	ErrSnapshotNotFound = errors.New("snapshot not found")
	ErrSnapshotExists   = errors.New("a snapshot with that name already exists")
	ErrInvalidSnapshot  = errors.New("a snapshot needs a name")
	// ErrNewerSnapshot: a newer NexusQL wrote the snapshot, so this one doesn't read it.
	ErrNewerSnapshot = errors.New("this snapshot was saved by a newer NexusQL; update this one with `nexusql update`")
)

// Snapshot is a project's schema as it was at one moment: no rows.
type Snapshot struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	Name      string    `json:"name"`
	Schema    string    `json:"schema"` // the schema (MySQL: database) it was taken of
	Provider  string    `json:"provider"`
	Tables    int       `json:"tables"`
	Views     int       `json:"views"`
	TakenAt   time.Time `json:"takenAt"`
}

// Snapshots keeps each snapshot in ~/.nexusql/snapshots/<project>/<id>.json; the schema is
// stored as given, so this package needs nothing of the database layer.
type Snapshots interface {
	List(projectID string) []Snapshot // newest first
	Save(projectID, name, schemaName, provider string, tables, views int, schema json.RawMessage) (Snapshot, error)
	Get(projectID, id string) (Snapshot, json.RawMessage, error)
	Delete(projectID, id string) error
	DeleteProject(projectID string) error
}

const snapshotVersion = 1

type snapshotFile struct {
	Version  int             `json:"version"`
	Snapshot Snapshot        `json:"snapshot"`
	Schema   json.RawMessage `json:"schema"`
}

type snapshots struct {
	mu  sync.Mutex
	dir string
}

// NewSnapshots opens the snapshot store; its folder is made by the first snapshot.
func NewSnapshots() (Snapshots, error) {
	dir, err := nexusqlDir()
	if err != nil {
		return nil, err
	}
	return &snapshots{dir: filepath.Join(dir, "snapshots")}, nil
}

// safeID keeps ids to one path element of our own making: nothing can name a file outside.
var safeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (s *snapshots) path(projectID, id string) (string, bool) {
	if !safeID.MatchString(projectID) || !safeID.MatchString(id) {
		return "", false
	}
	return filepath.Join(s.dir, projectID, id+".json"), true
}

func (s *snapshots) read(path string) (snapshotFile, error) {
	var f snapshotFile
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, ErrSnapshotNotFound
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	if f.Version > snapshotVersion {
		return f, ErrNewerSnapshot
	}
	return f, nil
}

func (s *snapshots) List(projectID string) []Snapshot {
	out := []Snapshot{}
	if !safeID.MatchString(projectID) {
		return out
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(filepath.Join(s.dir, projectID))
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		if f, err := s.read(filepath.Join(s.dir, projectID, e.Name())); err == nil {
			out = append(out, f.Snapshot)
		}
	}
	slices.SortFunc(out, func(a, b Snapshot) int { return b.TakenAt.Compare(a.TakenAt) })
	return out
}

func (s *snapshots) Save(projectID, name, schemaName, provider string, tables, views int, schema json.RawMessage) (Snapshot, error) {
	name = strings.TrimSpace(name)
	if name == "" || !safeID.MatchString(projectID) {
		return Snapshot{}, ErrInvalidSnapshot
	}
	if slices.ContainsFunc(s.List(projectID), func(o Snapshot) bool { return strings.EqualFold(o.Name, name) }) {
		return Snapshot{}, ErrSnapshotExists
	}
	snap := Snapshot{ID: generateID(), ProjectID: projectID, Name: name, Schema: schemaName, Provider: provider,
		Tables: tables, Views: views, TakenAt: time.Now().UTC()}
	data, err := json.Marshal(snapshotFile{Version: snapshotVersion, Snapshot: snap, Schema: schema})
	if err != nil {
		return Snapshot{}, err
	}
	path, _ := s.path(projectID, snap.ID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Snapshot{}, err
	}
	if err := writeAtomic(path, data); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

func (s *snapshots) Get(projectID, id string) (Snapshot, json.RawMessage, error) {
	path, ok := s.path(projectID, id)
	if !ok {
		return Snapshot{}, nil, ErrSnapshotNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.read(path)
	if err != nil {
		return Snapshot{}, nil, err
	}
	return f.Snapshot, f.Schema, nil
}

func (s *snapshots) Delete(projectID, id string) error {
	path, ok := s.path(projectID, id)
	if !ok {
		return ErrSnapshotNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(path); errors.Is(err, os.ErrNotExist) {
		return ErrSnapshotNotFound
	} else if err != nil {
		return err
	}
	return nil
}

func (s *snapshots) DeleteProject(projectID string) error {
	if !safeID.MatchString(projectID) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(filepath.Join(s.dir, projectID))
}
