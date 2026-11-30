package projects_test

import (
	"errors"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
	"github.com/zalando/go-keyring"
)

// Runs against go-keyring's in-memory mock, never the machine's real keychain.
func TestKeychainFilesByProjectID(t *testing.T) {
	keyring.MockInit()
	k := projects.Keychain()
	if _, err := k.Get("p1"); !errors.Is(err, projects.ErrNoSecret) {
		t.Fatalf("empty keychain: %v, want ErrNoSecret", err)
	}
	if err := k.Set("p1", withPassword); err != nil {
		t.Fatal(err)
	}
	if got, err := k.Get("p1"); err != nil || got != withPassword {
		t.Fatalf("got %q, %v", got, err)
	}
	if err := k.Delete("p1"); err != nil {
		t.Fatal(err)
	}
	if err := k.Delete("p1"); !errors.Is(err, projects.ErrNoSecret) {
		t.Fatalf("second delete: %v, want ErrNoSecret", err)
	}
}
