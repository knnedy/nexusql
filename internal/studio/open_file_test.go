package studio_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
)

// sqliteFile makes a SQLite database named name and returns its path.
func sqliteFile(t *testing.T, name string) string {
	return strings.TrimPrefix(dbtest.SQLiteFile(t, name), "sqlite://")
}

func TestOpenFileSavesAProjectNamedAfterTheFile(t *testing.T) {
	s := newService(t)
	path := sqliteFile(t, "app.db")

	res, err := s.OpenFile(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	list := s.Projects()
	if res.ProjectID == "" || len(list) != 1 || list[0].ID != res.ProjectID || list[0].Name != "app" {
		t.Fatalf("result %+v, projects %+v", res, list)
	}
}

func TestOpenFileReusesTheFilesProject(t *testing.T) {
	s := newService(t)
	path := sqliteFile(t, "app.db")
	first, err := s.OpenFile(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.OpenFile(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if again.ProjectID != first.ProjectID || len(s.Projects()) != 1 {
		t.Fatalf("first %s, again %s, projects %d", first.ProjectID, again.ProjectID, len(s.Projects()))
	}
}

func TestOpenFileNumbersANameAnotherDatabaseHas(t *testing.T) {
	s := newService(t)
	if _, err := s.OpenFile(context.Background(), sqliteFile(t, "app.db")); err != nil {
		t.Fatal(err)
	}
	res, err := s.OpenFile(context.Background(), sqliteFile(t, "app.db")) // another folder
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range s.Projects() {
		if p.ID == res.ProjectID && p.Name != "app 2" {
			t.Fatalf("named %q, want app 2", p.Name)
		}
	}
	if len(s.Projects()) != 2 {
		t.Fatalf("%d projects, want 2", len(s.Projects()))
	}
}

func TestOpenFileSavesARelativePathAsAbsolute(t *testing.T) {
	s := newService(t)
	path := sqliteFile(t, "app.db")
	t.Chdir(filepath.Dir(path))

	if _, err := s.OpenFile(context.Background(), "app.db"); err != nil {
		t.Fatal(err)
	}
	if uri := s.Projects()[0].DisplayURI; !strings.Contains(uri, filepath.ToSlash(filepath.Dir(path))) {
		t.Fatalf("saved %q, want the absolute path", uri)
	}
}

func TestOpenFileNeverCreatesAMissingFile(t *testing.T) {
	s := newService(t)
	path := filepath.Join(t.TempDir(), "typo.db")

	if _, err := s.OpenFile(context.Background(), path); err == nil {
		t.Fatal("opened a file that is not there")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("created %s", path)
	}
	if len(s.Projects()) != 0 {
		t.Fatal("saved a project for it")
	}
}
