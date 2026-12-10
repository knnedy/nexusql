package projects_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/projects"
)

func newSnapshots(t *testing.T) (projects.Snapshots, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s, err := projects.NewSnapshots()
	if err != nil {
		t.Fatal(err)
	}
	return s, filepath.Join(home, ".nexusql", "snapshots")
}

func shotNames(list []projects.Snapshot) []string {
	out := []string{}
	for _, s := range list {
		out = append(out, s.Name)
	}
	return out
}

var schemaJSON = json.RawMessage(`{"tables":[{"name":"books"}]}`)

func TestSnapshots(t *testing.T) {
	t.Run("nothing is written until one is taken", func(t *testing.T) {
		s, dir := newSnapshots(t)
		if got := s.List("p1"); len(got) != 0 {
			t.Fatalf("List = %v, want none", got)
		}
		if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("snapshots/ exists before any snapshot: %v", err)
		}
	})

	t.Run("kept per project, newest first, with their schema, across a restart", func(t *testing.T) {
		s, dir := newSnapshots(t)
		first, err := s.Save("p1", " before reviews ", "public", "postgres", 5, 1, schemaJSON)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
		if _, err := s.Save("p1", "after reviews", "public", "postgres", 6, 1, schemaJSON); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Save("p2", "before reviews", "public", "postgres", 1, 0, schemaJSON); err != nil {
			t.Fatal(err)
		}
		again, err := projects.NewSnapshots()
		if err != nil {
			t.Fatal(err)
		}
		if got := shotNames(again.List("p1")); !equal(got, []string{"after reviews", "before reviews"}) {
			t.Fatalf("p1 = %q, want newest first, trimmed", got)
		}
		meta, sch, err := again.Get("p1", first.ID)
		if err != nil || meta.Name != "before reviews" || meta.Schema != "public" || meta.Provider != "postgres" || meta.Tables != 5 || meta.Views != 1 || meta.TakenAt.IsZero() || string(sch) != string(schemaJSON) {
			t.Fatalf("Get = %+v, %s, %v", meta, sch, err)
		}
		if runtime.GOOS != "windows" {
			info, err := os.Stat(filepath.Join(dir, "p1", first.ID+".json"))
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("file = %v, %v; want it private to the user", info, err)
			}
			for _, d := range []string{dir, filepath.Join(dir, "p1")} {
				if info, err := os.Stat(d); err != nil || info.Mode().Perm() != 0o700 {
					t.Fatalf("folder %s = %v, %v; want it private to the user", d, info, err)
				}
			}
		}
	})

	t.Run("a name is needed and taken once per project", func(t *testing.T) {
		s, _ := newSnapshots(t)
		if _, err := s.Save("p1", "  ", "public", "postgres", 0, 0, schemaJSON); !errors.Is(err, projects.ErrInvalidSnapshot) {
			t.Fatalf("blank name: %v", err)
		}
		if _, err := s.Save("p1", "v1", "public", "postgres", 0, 0, schemaJSON); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Save("p1", "V1", "public", "postgres", 0, 0, schemaJSON); !errors.Is(err, projects.ErrSnapshotExists) {
			t.Fatalf("same name: %v", err)
		}
	})

	t.Run("deleting one, then a project's", func(t *testing.T) {
		s, dir := newSnapshots(t)
		a, _ := s.Save("p1", "a", "public", "postgres", 0, 0, schemaJSON)
		if _, err := s.Save("p1", "b", "public", "postgres", 0, 0, schemaJSON); err != nil {
			t.Fatal(err)
		}
		if err := s.Delete("p1", a.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.Delete("p1", a.ID); !errors.Is(err, projects.ErrSnapshotNotFound) {
			t.Fatalf("twice: %v", err)
		}
		if got := shotNames(s.List("p1")); !equal(got, []string{"b"}) {
			t.Fatalf("after delete = %q", got)
		}
		if err := s.DeleteProject("p1"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "p1")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("p1's folder is left: %v", err)
		}
		if err := s.DeleteProject("never"); err != nil {
			t.Fatalf("a project with none: %v", err)
		}
	})

	t.Run("ids that aren't ours never reach the file system", func(t *testing.T) {
		s, dir := newSnapshots(t)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(dir, "..", "projects.json")
		if err := os.WriteFile(outside, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, bad := range [][2]string{{"p1", "../../projects"}, {"..", "x"}, {"p1/../..", "projects"}, {"", "x"}, {"p1", ""}} {
			if _, _, err := s.Get(bad[0], bad[1]); !errors.Is(err, projects.ErrSnapshotNotFound) {
				t.Errorf("Get(%q, %q) = %v, want not found", bad[0], bad[1], err)
			}
			if err := s.Delete(bad[0], bad[1]); !errors.Is(err, projects.ErrSnapshotNotFound) {
				t.Errorf("Delete(%q, %q) = %v, want not found", bad[0], bad[1], err)
			}
		}
		if err := s.DeleteProject(".."); err != nil {
			t.Fatalf("DeleteProject(..) = %v", err)
		}
		if _, err := os.Stat(outside); err != nil {
			t.Fatalf("a file outside snapshots/ was touched: %v", err)
		}
	})

	t.Run("a file from a newer NexusQL is left alone", func(t *testing.T) {
		s, dir := newSnapshots(t)
		a, _ := s.Save("p1", "a", "public", "postgres", 0, 0, schemaJSON)
		path := filepath.Join(dir, "p1", a.ID+".json")
		if err := os.WriteFile(path, []byte(`{"version":99,"snapshot":{"name":"a"},"schema":{}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.Get("p1", a.ID); !errors.Is(err, projects.ErrNewerSnapshot) {
			t.Fatalf("Get = %v, want ErrNewerSnapshot", err)
		}
		if got := s.List("p1"); len(got) != 0 {
			t.Fatalf("List = %v, want the newer one left out", got)
		}
	})
}
