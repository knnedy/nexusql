package sample_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	_ "github.com/knnedy/nexusql/internal/db/sqlite"
	"github.com/knnedy/nexusql/internal/sample"
)

func TestBuildMakesTheSeededBookshop(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sample", "bookshop.db")
	if err := sample.Build(ctx, path); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Connect(ctx, sample.URI(path), db.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	schema, err := conn.Impl.IntrospectSchema(ctx, conn.Impl.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.Tables) != 12 || len(schema.Relations) != 12 {
		t.Fatalf("want 12 tables and 12 keys, got %d and %d", len(schema.Tables), len(schema.Relations))
	}
	counts, err := conn.Impl.RowCounts(ctx, schema.Tables)
	if err != nil {
		t.Fatal(err)
	}
	for _, tbl := range schema.Tables {
		if counts[tbl.Name].Rows == 0 {
			t.Errorf("%s has no rows", tbl.Name)
		}
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.part"))
	if len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

func TestBuildLeavesNothingWhenItFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bookshop.db")
	// A folder in the way fails the last step, after the whole file is written.
	if err := os.MkdirAll(filepath.Join(path, "taken"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := sample.Build(context.Background(), path); err == nil {
		t.Fatal("want an error when the path is taken")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "bookshop.db" {
		t.Fatalf("want only the folder that was in the way, got %v", entries)
	}
}

func TestURIIsAbsoluteWithForwardSlashes(t *testing.T) {
	if got := sample.URI("/home/you/.nexusql/sample/bookshop.db"); got != "sqlite:///home/you/.nexusql/sample/bookshop.db" {
		t.Fatalf("got %s", got)
	}
}
