package projects

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	ErrQueryNotFound = errors.New("saved query not found")
	ErrQueryExists   = errors.New("a saved query with that name already exists")
	ErrInvalidQuery  = errors.New("a saved query needs a name and some SQL")
	// ErrNewerQueries: a newer NexusQL wrote queries.json, so it is not overwritten.
	ErrNewerQueries = errors.New("queries.json was saved by a newer NexusQL; update this one with `nexusql update`")
)

// SavedQuery is SQL kept under a name, in one project.
type SavedQuery struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	Name      string    `json:"name"`
	SQL       string    `json:"sql"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Queries keeps saved queries in ~/.nexusql/queries.json, apart from projects.json so
// older builds read their projects as before.
type Queries interface {
	List(projectID string) []SavedQuery // by name
	// Save adds a query (empty id) or changes the one with id.
	Save(projectID, id, name, sql string) (SavedQuery, error)
	Delete(projectID, id string) error
	DeleteProject(projectID string) error
}

const queriesVersion = 1

type queriesFile struct {
	Version int          `json:"version"`
	Queries []SavedQuery `json:"queries"`
}

type queries struct {
	mu   sync.Mutex
	path string
}

// NewQueries opens the saved-query store; the file is created by the first save.
func NewQueries() (Queries, error) {
	dir, err := nexusqlDir()
	if err != nil {
		return nil, err
	}
	return &queries{path: filepath.Join(dir, "queries.json")}, nil
}

// read loads the file on every call, since another NexusQL may have saved since.
func (q *queries) read() (queriesFile, error) {
	var f queriesFile
	data, err := os.ReadFile(q.path)
	if errors.Is(err, os.ErrNotExist) {
		return queriesFile{Version: queriesVersion}, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("read queries.json: %w", err)
	}
	if f.Version > queriesVersion {
		return f, fmt.Errorf("%w (format %d; this one knows %d)", ErrNewerQueries, f.Version, queriesVersion)
	}
	return f, nil
}

func (q *queries) write(f queriesFile) error {
	f.Version = queriesVersion
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(q.path, data)
}

func (q *queries) List(projectID string) []SavedQuery {
	q.mu.Lock()
	defer q.mu.Unlock()
	f, err := q.read()
	if err != nil {
		return []SavedQuery{}
	}
	out := []SavedQuery{}
	for _, s := range f.Queries {
		if s.ProjectID == projectID {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b SavedQuery) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

func (q *queries) Save(projectID, id, name, sql string) (SavedQuery, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.TrimSpace(sql) == "" {
		return SavedQuery{}, ErrInvalidQuery
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	f, err := q.read()
	if err != nil {
		return SavedQuery{}, err
	}
	at := -1
	for i, s := range f.Queries {
		if s.ProjectID != projectID {
			continue
		}
		if s.ID == id {
			at = i
		} else if strings.EqualFold(s.Name, name) {
			return SavedQuery{}, ErrQueryExists
		}
	}
	now := time.Now().UTC()
	switch {
	case id == "":
		f.Queries = append(f.Queries, SavedQuery{ID: generateID(), ProjectID: projectID, Name: name, SQL: sql, CreatedAt: now, UpdatedAt: now})
		at = len(f.Queries) - 1
	case at < 0:
		return SavedQuery{}, ErrQueryNotFound
	default:
		f.Queries[at].Name, f.Queries[at].SQL, f.Queries[at].UpdatedAt = name, sql, now
	}
	if err := q.write(f); err != nil {
		return SavedQuery{}, err
	}
	return f.Queries[at], nil
}

func (q *queries) Delete(projectID, id string) error {
	return q.remove(func(s SavedQuery) bool { return s.ProjectID == projectID && s.ID == id }, true)
}

func (q *queries) DeleteProject(projectID string) error {
	return q.remove(func(s SavedQuery) bool { return s.ProjectID == projectID }, false)
}

// remove drops the matching queries; with must, finding none is ErrQueryNotFound.
func (q *queries) remove(match func(SavedQuery) bool, must bool) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	f, err := q.read()
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(slices.Clone(f.Queries), match)
	switch {
	case len(kept) == len(f.Queries) && must:
		return ErrQueryNotFound
	case len(kept) == len(f.Queries):
		return nil
	}
	f.Queries = kept
	return q.write(f)
}
