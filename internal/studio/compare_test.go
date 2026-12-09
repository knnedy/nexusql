package studio_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/studio"
)

func run(t *testing.T, s *studio.Service, sql ...string) {
	t.Helper()
	for _, q := range sql {
		if _, err := s.Query(context.Background(), q, true); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

func TestCompareWith(t *testing.T) {
	ctx := context.Background()
	s := newService(t)
	otherURI := dbtest.SQLiteFile(t, "other.db")
	other, err := s.Connect(ctx, otherURI, "other")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT)`, `CREATE TABLE loans (id INTEGER PRIMARY KEY)`)
	if _, err := s.Connect(ctx, sqliteURI(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT NOT NULL)`)

	got, err := s.CompareWith(ctx, other.ProjectID, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.There.Name != "other" || got.There.Provider != db.ProviderKindSQLite || got.Schema != "" {
		t.Errorf("there = %+v, schema %q", got.There, got.Schema)
	}
	tables := got.Diff.Tables
	if len(tables) != 2 || tables[0].Name != "loans" || tables[0].Side != db.There ||
		tables[1].Name != "users" || len(tables[1].Columns) != 1 || tables[1].Columns[0].Differs[0] != "required" {
		t.Fatalf("diff = %+v", tables)
	}
	sch, err := s.Schema(ctx, "")
	if err != nil || len(sch.Tables) != 1 {
		t.Fatalf("the open project changed: %+v, %v", sch, err)
	}

	if _, err := s.CompareWith(ctx, "nope", ""); !errors.Is(err, studio.ErrNotFound) {
		t.Errorf("unknown project: %v", err)
	}
	if _, err := s.CompareWith(ctx, other.ProjectID, "elsewhere"); !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "elsewhere") {
		t.Errorf("unknown schema: %v", err)
	}
	path := strings.TrimPrefix(otherURI, "sqlite://")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompareWith(ctx, other.ProjectID, ""); !errors.Is(err, studio.ErrInvalid) {
		t.Errorf("a missing file: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("comparing created %s", path)
	}
}

func TestMatchWith(t *testing.T) {
	ctx := context.Background()
	s := newService(t)
	other, err := s.Connect(ctx, dbtest.SQLiteFile(t, "other.db"), "other")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT)`, `CREATE TABLE loans (id INTEGER PRIMARY KEY)`, `CREATE INDEX users_email ON users (email)`)
	if _, err := s.Connect(ctx, sqliteURI(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT NOT NULL)`, `CREATE TABLE drafts (id INTEGER PRIMARY KEY)`)

	m, err := s.MatchWith(ctx, other.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	// users.email turns nullable: a rebuild on SQLite, with foreign keys off around it
	if !strings.HasPrefix(m.SQL, "PRAGMA foreign_keys = OFF;\nBEGIN;\nDROP TABLE \"drafts\";") || !strings.HasSuffix(m.SQL, "COMMIT;\nPRAGMA foreign_keys = ON;") ||
		!strings.Contains(m.SQL, `ALTER TABLE "nexusql_new_users" RENAME TO "users";`) || len(m.Skipped) > 0 || len(m.Deletes) != 1 || m.Deletes[0] != "drafts" {
		t.Fatalf("matching = %s\nskipped %q, deletes %q", m.SQL, m.Skipped, m.Deletes)
	}
	if _, err := s.MatchWith(ctx, other.ProjectID, "", true, "DROP TABLE users;"); !errors.Is(err, studio.ErrConflict) {
		t.Fatalf("running SQL other than the script: %v", err)
	}
	if _, err := s.MatchWith(ctx, other.ProjectID, "", true, m.SQL); err != nil {
		t.Fatal(err)
	}
	got, err := s.CompareWith(ctx, other.ProjectID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Diff.Tables) > 0 {
		t.Fatalf("after running, still differs: %+v", got.Diff.Tables)
	}
	if _, err := s.MatchWith(ctx, other.ProjectID, "", true, ""); !errors.Is(err, studio.ErrInvalid) {
		t.Fatalf("nothing left to run: %v", err)
	}
}
