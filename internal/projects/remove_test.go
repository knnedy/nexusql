package projects_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
)

func TestRemoveAllDeletesEachPasswordThenTheFolder(t *testing.T) {
	home := t.TempDir()
	k := newKeychain()
	s := open(t, home, k)
	for i, uri := range []string{withPassword, "sqlite:///tmp/app.db"} {
		if _, err := s.Create(fmt.Sprint("p", i), uri, "postgres"); err != nil {
			t.Fatal(err)
		}
	}
	k.m["someone-else"] = "kept" // not a NexusQL project: must survive

	if err := projects.RemoveAll(k); err != nil {
		t.Fatal(err)
	}
	if len(k.m) != 1 || k.m["someone-else"] != "kept" {
		t.Fatalf("keychain left with %v", k.m)
	}
	if _, err := os.Stat(filepath.Join(home, ".nexusql")); !os.IsNotExist(err) {
		t.Fatalf("~/.nexusql still there: %v", err)
	}
}

func TestRemoveAllKeepsTheFolderWhenTheKeychainRefuses(t *testing.T) {
	home := t.TempDir()
	k := newKeychain()
	s := open(t, home, k)
	if _, err := s.Create("p", withPassword, "postgres"); err != nil {
		t.Fatal(err)
	}
	k.down = true

	if err := projects.RemoveAll(k); err == nil {
		t.Fatal("removed everything though the keychain refused")
	}
	// The folder holds the project IDs; without it the keychain entries could never be found.
	if !fileHas(t, home, `"secret": "keychain"`) && !fileHas(t, home, `"secret":"keychain"`) {
		t.Fatal("projects.json is gone or no longer names the keychain entry")
	}
}

func TestRemoveAllWithNothingSaved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	if err := projects.RemoveAll(newKeychain()); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveAllCarriesOnWhenAPasswordIsAlreadyGone(t *testing.T) {
	home := t.TempDir()
	k := newKeychain()
	s := open(t, home, k)
	if _, err := s.Create("p", withPassword, "postgres"); err != nil {
		t.Fatal(err)
	}
	clear(k.m) // removed from the keychain by hand

	if err := projects.RemoveAll(k); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".nexusql")); !os.IsNotExist(err) {
		t.Fatalf("~/.nexusql still there: %v", err)
	}
}
