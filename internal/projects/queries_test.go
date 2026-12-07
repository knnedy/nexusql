package projects_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
)

func newQueries(t *testing.T) (projects.Queries, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	q, err := projects.NewQueries()
	if err != nil {
		t.Fatal(err)
	}
	return q, filepath.Join(home, ".nexusql", "queries.json")
}

func names(list []projects.SavedQuery) []string {
	out := []string{}
	for _, q := range list {
		out = append(out, q.Name)
	}
	return out
}

func TestSavedQueries(t *testing.T) {
	t.Run("nothing is written until a query is saved", func(t *testing.T) {
		q, path := newQueries(t)
		if got := q.List("p1"); len(got) != 0 {
			t.Fatalf("List = %v, want none", got)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("queries.json exists before any save: %v", err)
		}
	})

	t.Run("saves per project, listed by name, and survive a restart", func(t *testing.T) {
		q, path := newQueries(t)
		for _, s := range []struct{ project, name, sql string }{
			{"p1", "  orders by month ", "SELECT 1"}, {"p1", "Active users", "SELECT 2"}, {"p2", "orders by month", "SELECT 3"},
		} {
			if _, err := q.Save(s.project, "", s.name, s.sql); err != nil {
				t.Fatal(err)
			}
		}
		again, err := projects.NewQueries()
		if err != nil {
			t.Fatal(err)
		}
		got := again.List("p1")
		if want := []string{"Active users", "orders by month"}; !equal(names(got), want) {
			t.Fatalf("p1 = %q, want %q (trimmed, by name)", names(got), want)
		}
		if got[1].SQL != "SELECT 1" || got[1].ID == "" || got[1].CreatedAt.IsZero() {
			t.Fatalf("saved = %+v", got[1])
		}
		if len(again.List("p2")) != 1 {
			t.Fatalf("p2 = %v, want its one query", again.List("p2"))
		}
		if info, err := os.Stat(path); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
			t.Fatalf("queries.json: %v %v, want mode 0600", info, err)
		}
	})

	t.Run("saving with an id changes that query", func(t *testing.T) {
		q, _ := newQueries(t)
		first, err := q.Save("p1", "", "a", "SELECT 1")
		if err != nil {
			t.Fatal(err)
		}
		changed, err := q.Save("p1", first.ID, "b", "SELECT 2")
		if err != nil {
			t.Fatal(err)
		}
		list := q.List("p1")
		if len(list) != 1 || list[0].Name != "b" || list[0].SQL != "SELECT 2" || !list[0].CreatedAt.Equal(first.CreatedAt) || changed.ID != first.ID {
			t.Fatalf("after change: %+v, want one query b / SELECT 2 created at %v", list, first.CreatedAt)
		}
		if _, err := q.Save("p2", first.ID, "c", "SELECT 3"); !errors.Is(err, projects.ErrQueryNotFound) {
			t.Fatalf("another project's id: err = %v, want ErrQueryNotFound", err)
		}
	})

	t.Run("names are unique within a project, ignoring case", func(t *testing.T) {
		q, _ := newQueries(t)
		a, _ := q.Save("p1", "", "Orders", "SELECT 1")
		if _, err := q.Save("p1", "", "orders", "SELECT 2"); !errors.Is(err, projects.ErrQueryExists) {
			t.Fatalf("duplicate: err = %v, want ErrQueryExists", err)
		}
		if _, err := q.Save("p1", a.ID, "ORDERS", "SELECT 3"); err != nil {
			t.Fatalf("renaming a query to its own name: %v", err)
		}
		if _, err := q.Save("p2", "", "Orders", "SELECT 1"); err != nil {
			t.Fatalf("same name in another project: %v", err)
		}
	})

	t.Run("refuses an empty name or empty SQL", func(t *testing.T) {
		q, _ := newQueries(t)
		for _, c := range [][2]string{{" ", "SELECT 1"}, {"x", " \n "}} {
			if _, err := q.Save("p1", "", c[0], c[1]); !errors.Is(err, projects.ErrInvalidQuery) {
				t.Errorf("Save(%q, %q): err = %v, want ErrInvalidQuery", c[0], c[1], err)
			}
		}
	})

	t.Run("deletes one query, or every query of a project", func(t *testing.T) {
		q, _ := newQueries(t)
		a, _ := q.Save("p1", "", "a", "SELECT 1")
		_, _ = q.Save("p1", "", "b", "SELECT 2")
		_, _ = q.Save("p2", "", "c", "SELECT 3")
		if err := q.Delete("p1", a.ID); err != nil {
			t.Fatal(err)
		}
		if err := q.Delete("p1", a.ID); !errors.Is(err, projects.ErrQueryNotFound) {
			t.Fatalf("second delete: err = %v, want ErrQueryNotFound", err)
		}
		if err := q.DeleteProject("p1"); err != nil {
			t.Fatal(err)
		}
		if len(q.List("p1")) != 0 || len(q.List("p2")) != 1 {
			t.Fatalf("p1 %v, p2 %v; want none and one", q.List("p1"), q.List("p2"))
		}
	})

	t.Run("sees what another NexusQL saved", func(t *testing.T) {
		q, _ := newQueries(t)
		other, _ := projects.NewQueries()
		if _, err := other.Save("p1", "", "from the other", "SELECT 1"); err != nil {
			t.Fatal(err)
		}
		if _, err := q.Save("p1", "", "mine", "SELECT 2"); err != nil {
			t.Fatal(err)
		}
		if got := names(q.List("p1")); !equal(got, []string{"from the other", "mine"}) {
			t.Fatalf("list = %q, want both", got)
		}
	})

	t.Run("never overwrites a file a newer NexusQL wrote", func(t *testing.T) {
		q, path := newQueries(t)
		newer := []byte(`{"version": 99, "queries": []}`)
		if err := os.WriteFile(path, newer, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := q.Save("p1", "", "a", "SELECT 1"); !errors.Is(err, projects.ErrNewerQueries) {
			t.Fatalf("err = %v, want ErrNewerQueries", err)
		}
		if got, _ := os.ReadFile(path); string(got) != string(newer) {
			t.Fatalf("file rewritten: %s", got)
		}
	})
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
