package projects_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/projects"
)

func newStore(t *testing.T) (projects.Store, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	return s, filepath.Join(home, ".nexusql", "projects.json")
}

// A reader (another NexusQL, a backup) never sees the file empty or cut short mid-save.
func TestSavesNeverLeaveAHalfWrittenFile(t *testing.T) {
	s, path := newStore(t)
	for i := range 200 {
		if _, err := s.Create(fmt.Sprintf("project %03d with a longish name", i), "postgres://u@localhost/db", db.ProviderKindPostgres); err != nil {
			t.Fatal(err)
		}
	}
	p := s.List()[0]
	done := make(chan struct{})
	bad := make(chan string, 1)
	go func() {
		defer close(bad)
		for {
			select {
			case <-done:
				return
			default:
			}
			data, err := os.ReadFile(path)
			var v any
			if err == nil && json.Unmarshal(data, &v) != nil {
				bad <- fmt.Sprintf("read %d bytes that do not parse", len(data))
				return
			}
		}
	}()
	for i := range 300 {
		if err := s.Rename(p.ID, fmt.Sprintf("renamed %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	close(done)
	if msg, ok := <-bad; ok {
		t.Fatal(msg)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("left beside projects.json: %v", entries)
	}
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 { // Windows has no Unix modes
		t.Fatalf("mode %v, want 0600", info.Mode().Perm())
	}
}

func TestAFailedSaveLeavesNothingBehind(t *testing.T) {
	s, path := newStore(t)
	if err := os.Mkdir(path, 0o700); err != nil { // a folder where the file goes: the rename fails
		t.Fatal(err)
	}
	if _, err := s.Create("shop", "postgres://u@localhost/shop", db.ProviderKindPostgres); err == nil {
		t.Fatal("want the save to fail")
	}
	if len(s.List()) != 0 {
		t.Fatal("a project that was not saved is still listed")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("left beside projects.json: %v", entries)
	}
}

// Two NexusQL processes share ~/.nexusql: each call sees what the other saved,
// and neither erases it. Each case is b's first call after a saved.
func TestTwoRunningCopiesKeepEachOthersChanges(t *testing.T) {
	pg := db.ProviderKindPostgres
	twoStores := func(t *testing.T) (a, b projects.Store, shop *projects.Project) {
		a, _ = newStore(t)
		b, err := projects.NewStore(nil) // same HOME: another process
		if err != nil {
			t.Fatal(err)
		}
		shop, err = a.Create("shop", "postgres://u@localhost/shop", pg)
		if err != nil {
			t.Fatal(err)
		}
		return a, b, shop
	}
	saved := func(t *testing.T) map[string]bool {
		fresh, err := projects.NewStore(nil)
		if err != nil {
			t.Fatal(err)
		}
		names := map[string]bool{}
		for _, p := range fresh.List() {
			names[p.Name] = true
		}
		return names
	}

	t.Run("list", func(t *testing.T) {
		_, b, _ := twoStores(t)
		if got := len(b.List()); got != 1 {
			t.Fatalf("b lists %d, want 1", got)
		}
	})
	t.Run("get", func(t *testing.T) {
		_, b, shop := twoStores(t)
		if _, err := b.Get(shop.ID); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("create keeps the other's project and its name", func(t *testing.T) {
		_, b, _ := twoStores(t)
		if _, err := b.Create("shop", "postgres://u@elsewhere/shop", pg); err != projects.ErrProjectExists {
			t.Fatalf("b reused a's name: %v", err)
		}
		if _, err := b.Create("notes", "sqlite:///home/you/notes.db", db.ProviderKindSQLite); err != nil {
			t.Fatal(err)
		}
		if names := saved(t); len(names) != 2 || !names["shop"] || !names["notes"] {
			t.Fatalf("saved: %v", names)
		}
	})
	t.Run("rename", func(t *testing.T) {
		_, b, shop := twoStores(t)
		if err := b.Rename(shop.ID, "shop renamed"); err != nil {
			t.Fatal(err)
		}
		if names := saved(t); len(names) != 1 || !names["shop renamed"] {
			t.Fatalf("saved: %v", names)
		}
	})
	t.Run("delete", func(t *testing.T) {
		a, b, shop := twoStores(t)
		if _, err := a.Create("notes", "sqlite:///home/you/notes.db", db.ProviderKindSQLite); err != nil {
			t.Fatal(err)
		}
		if err := b.Delete(shop.ID); err != nil {
			t.Fatal(err)
		}
		if names := saved(t); len(names) != 1 || !names["notes"] {
			t.Fatalf("saved: %v", names)
		}
	})
	t.Run("touch", func(t *testing.T) {
		a, b, shop := twoStores(t)
		if err := a.Rename(shop.ID, "shop renamed"); err != nil {
			t.Fatal(err)
		}
		if err := b.Touch(shop.ID); err != nil {
			t.Fatal(err)
		}
		if names := saved(t); len(names) != 1 || !names["shop renamed"] {
			t.Fatalf("saved: %v", names)
		}
	})
}

// The file names its format, so a later NexusQL knows what it is reading.
func TestTheFileSaysItsFormat(t *testing.T) {
	s, path := newStore(t)
	if _, err := s.Create("shop", "postgres://u@localhost/shop", db.ProviderKindPostgres); err != nil {
		t.Fatal(err)
	}
	var file struct {
		Version  int               `json:"version"`
		Projects []json.RawMessage `json:"projects"`
	}
	data, _ := os.ReadFile(path)
	if err := json.Unmarshal(data, &file); err != nil || file.Version != 1 || len(file.Projects) != 1 {
		t.Fatalf("file = %s (err %v), want version 1 with one project", data, err)
	}
}

// writeFile puts data at HOME/.nexusql/projects.json before a store opens it.
func writeFile(t *testing.T, data string) (home, path string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path = filepath.Join(home, ".nexusql", "projects.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return home, path
}

const oldProject = `{"id":"p1","name":"shop","uri":"sqlite:///tmp/shop.db","provider":"sqlite",` +
	`"createdAt":"2026-11-01T10:00:00Z","lastOpenedAt":"2026-11-02T10:00:00Z"}`

// Files from 0.x, a bare list, still open, and are saved in the current format.
func TestAFileFromBeforeFormatVersionsStillOpens(t *testing.T) {
	_, path := writeFile(t, "["+oldProject+"]")
	s, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	if l := s.List(); len(l) != 1 || l[0].Name != "shop" || l[0].URI != "sqlite:///tmp/shop.db" {
		t.Fatalf("projects = %+v, want shop", l)
	}
	if err := s.Rename("p1", "store"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !bytes.Contains(data, []byte(`"version": 1`)) {
		t.Fatalf("saved %s, want the current format", data)
	}
}

// A file a newer NexusQL wrote is never overwritten: its format may hold what this one drops.
func TestAFileFromANewerNexusQLIsLeftAlone(t *testing.T) {
	newer := `{"version": 2, "projects": [` + oldProject + `]}`
	_, path := writeFile(t, newer)
	if _, err := projects.NewStore(nil); !errors.Is(err, projects.ErrNewerFormat) {
		t.Fatalf("NewStore err = %v, want ErrNewerFormat", err)
	}
	if data, _ := os.ReadFile(path); string(data) != newer {
		t.Fatalf("file changed to %s", data)
	}
}

// Nor when a newer NexusQL saves it while this one runs.
func TestAFileANewerNexusQLSavesMeanwhileIsLeftAlone(t *testing.T) {
	s, path := newStore(t)
	p, err := s.Create("shop", "postgres://u@localhost/shop", db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	newer := `{"version": 2, "projects": []}`
	if err := os.WriteFile(path, []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Rename(p.ID, "store"); !errors.Is(err, projects.ErrNewerFormat) {
		t.Fatalf("Rename err = %v, want ErrNewerFormat", err)
	}
	if data, _ := os.ReadFile(path); string(data) != newer {
		t.Fatalf("file changed to %s", data)
	}
}
