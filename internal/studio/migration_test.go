package studio_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestMigrationWith(t *testing.T) {
	ctx := context.Background()
	s := newService(t)
	other, err := s.Connect(ctx, dbtest.SQLiteFile(t, "other.db"), "other")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT)`, `CREATE TABLE loans (id INTEGER PRIMARY KEY)`, `CREATE INDEX users_email ON users (email)`)
	here, err := s.Connect(ctx, sqliteURI(t), "here")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT NOT NULL)`, `CREATE TABLE drafts (id INTEGER PRIMARY KEY)`)
	before, err := s.TakeSnapshot(ctx, here.ProjectID, "before")
	if err != nil {
		t.Fatal(err)
	}

	mig, err := s.MigrationWith(ctx, other.ProjectID, "")
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.MatchWith(ctx, other.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if mig.Up.SQL != m.SQL || !slices.Equal(mig.Up.Deletes, []string{"drafts"}) {
		t.Fatalf("up = %+v, want the SQL to match %q", mig.Up, m.SQL)
	}
	if !slices.Equal(mig.Down.Deletes, []string{"loans"}) || mig.Down.Statements == 0 {
		t.Fatalf("down = %+v, want it to delete what up adds", mig.Down)
	}

	// up then down leaves the schema as it was
	if _, err := s.MatchWith(ctx, other.ProjectID, "", true, m.SQL); err != nil {
		t.Fatal(err)
	}
	run(t, s, mig.Down.SQL)
	got, err := s.CompareSnapshot(ctx, here.ProjectID, before.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Diff.Tables)+len(got.Diff.Views)+len(got.Diff.Enums) > 0 {
		t.Fatalf("after up and down, differs from before: %+v", got.Diff)
	}

	t.Run("snapshot", func(t *testing.T) {
		run(t, s, `CREATE TABLE reviews (id INTEGER PRIMARY KEY)`)
		mig, err := s.MigrationSnapshot(ctx, here.ProjectID, before.ID)
		if err != nil {
			t.Fatal(err)
		}
		back, err := s.MatchSnapshot(ctx, here.ProjectID, before.ID, false, "")
		if err != nil {
			t.Fatal(err)
		}
		if mig.Up.SQL != back.SQL || !slices.Equal(mig.Up.Deletes, []string{"reviews"}) || !strings.HasPrefix(mig.Down.SQL, `CREATE TABLE "reviews"`) || len(mig.Down.Deletes) > 0 {
			t.Fatalf("migration = %+v", mig)
		}
		if _, err := s.MigrationSnapshot(ctx, here.ProjectID, "nope"); !errors.Is(err, studio.ErrNotFound) {
			t.Fatalf("unknown snapshot: %v", err)
		}
	})
	if _, err := s.MigrationWith(ctx, "ghost", ""); !errors.Is(err, studio.ErrNotFound) {
		t.Fatalf("unknown project: %v", err)
	}
}
