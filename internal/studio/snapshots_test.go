package studio_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestSnapshots(t *testing.T) {
	ctx := context.Background()
	s := newService(t)
	hereURI := sqliteURI(t)
	here, err := s.Connect(ctx, hereURI, "here")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT)`, `CREATE VIEW titles AS SELECT title FROM books`)

	snap, err := s.TakeSnapshot(ctx, here.ProjectID, "before reviews")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Name != "before reviews" || snap.Tables != 1 || snap.Views != 1 || snap.Provider != string(db.ProviderKindSQLite) {
		t.Fatalf("snapshot = %+v", snap)
	}
	if list, err := s.Snapshots(here.ProjectID); err != nil || len(list) != 1 || list[0].ID != snap.ID {
		t.Fatalf("Snapshots = %+v, %v", list, err)
	}

	t.Run("compares the schema now with it", func(t *testing.T) {
		run(t, s, `CREATE TABLE reviews (id INTEGER PRIMARY KEY, book_id INTEGER REFERENCES books (id))`, `INSERT INTO reviews (id) VALUES (1)`)
		got, err := s.CompareSnapshot(ctx, here.ProjectID, snap.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.There.ID != snap.ID || got.There.Name != "before reviews" || got.There.Provider != db.ProviderKindSQLite {
			t.Errorf("there = %+v", got.There)
		}
		if len(got.Diff.Tables) != 1 || got.Diff.Tables[0].Name != "reviews" || got.Diff.Tables[0].Side != db.Here {
			t.Fatalf("diff = %+v", got.Diff.Tables)
		}
	})

	t.Run("goes back to it", func(t *testing.T) {
		m, err := s.MatchSnapshot(ctx, here.ProjectID, snap.ID, false, "")
		if err != nil || !strings.Contains(m.SQL, `DROP TABLE "reviews";`) || len(m.Deletes) != 1 || m.Deletes[0] != "reviews" {
			t.Fatalf("matching = %+v, %v", m, err)
		}
		if _, err := s.MatchSnapshot(ctx, here.ProjectID, snap.ID, true, m.SQL+" "); !errors.Is(err, studio.ErrConflict) {
			t.Fatalf("run with other SQL = %v, want a conflict", err)
		}
		if _, err := s.MatchSnapshot(ctx, here.ProjectID, snap.ID, true, m.SQL); err != nil {
			t.Fatal(err)
		}
		got, err := s.CompareSnapshot(ctx, here.ProjectID, snap.ID)
		if err != nil || len(got.Diff.Tables)+len(got.Diff.Views) > 0 {
			t.Fatalf("after going back: %+v, %v", got.Diff, err)
		}
	})

	t.Run("refuses what it can't stand behind", func(t *testing.T) {
		if _, err := s.TakeSnapshot(ctx, here.ProjectID, "BEFORE REVIEWS"); !errors.Is(err, studio.ErrConflict) {
			t.Errorf("same name: %v", err)
		}
		if _, err := s.TakeSnapshot(ctx, here.ProjectID, " "); !errors.Is(err, studio.ErrInvalid) {
			t.Errorf("no name: %v", err)
		}
		if _, err := s.CompareSnapshot(ctx, here.ProjectID, "nope"); !errors.Is(err, studio.ErrNotFound) {
			t.Errorf("unknown snapshot: %v", err)
		}
		if _, err := s.TakeSnapshot(ctx, "nope", "x"); !errors.Is(err, studio.ErrNotFound) {
			t.Errorf("unknown project: %v", err)
		}
	})

	t.Run("a snapshot belongs to the project that is open", func(t *testing.T) {
		if _, err := s.Connect(ctx, dbtest.SQLiteFile(t, "other.db"), "other"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.TakeSnapshot(ctx, here.ProjectID, "while other is open"); !errors.Is(err, studio.ErrConflict) {
			t.Errorf("snapshot of a project that isn't open: %v", err)
		}
		if _, err := s.CompareSnapshot(ctx, here.ProjectID, snap.ID); !errors.Is(err, studio.ErrConflict) {
			t.Errorf("compare while another project is open: %v", err)
		}
		if _, err := s.MatchSnapshot(ctx, here.ProjectID, snap.ID, false, ""); !errors.Is(err, studio.ErrConflict) {
			t.Errorf("go back while another project is open: %v", err)
		}
		if _, err := s.Connect(ctx, hereURI, "here"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("deleting one, and with its project", func(t *testing.T) {
		b, err := s.TakeSnapshot(ctx, here.ProjectID, "b")
		if err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteSnapshot(here.ProjectID, b.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteSnapshot(here.ProjectID, b.ID); !errors.Is(err, studio.ErrNotFound) {
			t.Errorf("twice: %v", err)
		}
		if err := s.DeleteProject(here.ProjectID); err != nil {
			t.Fatal(err)
		}
		home, _ := os.UserHomeDir()
		if _, err := os.Stat(filepath.Join(home, ".nexusql", "snapshots", here.ProjectID)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("snapshots outlived their project: %v", err)
		}
	})
}
