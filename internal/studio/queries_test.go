package studio_test

import (
	"errors"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestSavedQueries(t *testing.T) {
	s := newService(t)
	p, err := s.CreateProject("shop", "sqlite:///tmp/shop.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("saves, lists, changes and deletes a project's queries without a connection", func(t *testing.T) {
		q, err := s.SaveQuery(p.ID, "", "orders", "SELECT * FROM orders")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.SaveQuery(p.ID, q.ID, "all orders", "SELECT * FROM orders ORDER BY id"); err != nil {
			t.Fatal(err)
		}
		list, err := s.SavedQueries(p.ID)
		if err != nil || len(list) != 1 || list[0].Name != "all orders" {
			t.Fatalf("list = %+v (%v), want all orders", list, err)
		}
		if err := s.DeleteQuery(p.ID, q.ID); err != nil {
			t.Fatal(err)
		}
		if list, _ := s.SavedQueries(p.ID); len(list) != 0 {
			t.Fatalf("after delete: %+v", list)
		}
	})

	t.Run("says what is wrong in the terms the API answers with", func(t *testing.T) {
		if _, err := s.SaveQuery(p.ID, "", "dup", "SELECT 1"); err != nil {
			t.Fatal(err)
		}
		for name, c := range map[string]struct {
			err  error
			want error
		}{
			"unknown project":  {func() error { _, err := s.SavedQueries("ghost"); return err }(), studio.ErrNotFound},
			"save to ghost":    {func() error { _, err := s.SaveQuery("ghost", "", "a", "SELECT 1"); return err }(), studio.ErrNotFound},
			"duplicate name":   {func() error { _, err := s.SaveQuery(p.ID, "", "DUP", "SELECT 2"); return err }(), studio.ErrConflict},
			"no name":          {func() error { _, err := s.SaveQuery(p.ID, "", "", "SELECT 2"); return err }(), studio.ErrInvalid},
			"unknown query":    {func() error { _, err := s.SaveQuery(p.ID, "nope", "x", "SELECT 2"); return err }(), studio.ErrNotFound},
			"delete a missing": {s.DeleteQuery(p.ID, "nope"), studio.ErrNotFound},
		} {
			if !errors.Is(c.err, c.want) {
				t.Errorf("%s: err = %v, want %v", name, c.err, c.want)
			}
		}
	})

	t.Run("deleting a project deletes its saved queries", func(t *testing.T) {
		other, err := s.CreateProject("other", "sqlite:///tmp/other.db")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.SaveQuery(other.ID, "", "kept?", "SELECT 1"); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteProject(other.ID); err != nil {
			t.Fatal(err)
		}
		left, err := projects.NewQueries() // the same file, read directly
		if err != nil {
			t.Fatal(err)
		}
		if list := left.List(other.ID); len(list) != 0 {
			t.Fatalf("the deleted project's queries are still saved: %+v", list)
		}
		if _, err := s.SavedQueries(other.ID); !errors.Is(err, studio.ErrNotFound) {
			t.Fatalf("the deleted project: err = %v, want ErrNotFound", err)
		}
	})
}
