package studio_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestOpenSampleBuildsOnceThenReopensTheSameProject(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s := newServiceWith(t, studio.Config{SampleDir: dir})

	first, err := s.OpenSample(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if first.Provider != db.ProviderKindSQLite || first.ProjectID == "" {
		t.Fatalf("got %+v", first)
	}
	if _, err := os.Stat(filepath.Join(dir, "bookshop.db")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Query(ctx, "DELETE FROM shipments", true); err != nil {
		t.Fatal(err)
	}
	// Renamed or not, the sample is found by its file, and the file is not rebuilt.
	if err := s.RenameProject(first.ProjectID, "my bookshop"); err != nil {
		t.Fatal(err)
	}
	again, err := s.OpenSample(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again.ProjectID != first.ProjectID {
		t.Fatalf("reopened as a new project: %s, want %s", again.ProjectID, first.ProjectID)
	}
	res, err := s.Query(ctx, "SELECT count(*) AS n FROM shipments", true)
	if err != nil {
		t.Fatal(err)
	}
	if n := res.Rows[0][0]; n != int64(0) {
		t.Fatalf("the sample was rebuilt: shipments has %v rows", n)
	}
	if got := len(s.Projects()); got != 1 {
		t.Fatalf("want one project, got %d", got)
	}
}

func TestSampleIsOffWhenSQLiteFilesAreRestricted(t *testing.T) {
	for name, cfg := range map[string]studio.Config{
		"no sample folder": {},
		"files off":        {SampleDir: t.TempDir(), Files: db.Options{NoFiles: true}},
		"files confined":   {SampleDir: t.TempDir(), Files: db.Options{FileRoot: t.TempDir()}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := newServiceWith(t, cfg).OpenSample(context.Background())
			if !errors.Is(err, studio.ErrConflict) {
				t.Fatalf("want a conflict, got %v", err)
			}
		})
	}
}
