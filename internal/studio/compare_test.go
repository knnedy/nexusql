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
