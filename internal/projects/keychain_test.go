package projects_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
	"github.com/zalando/go-keyring"
)

// realKeychain is set only by CI's Windows and macOS jobs: tests there use the OS keychain.
var realKeychain = os.Getenv("NEXUSQL_KEYCHAIN_TEST") == "1"

// Runs against go-keyring's in-memory mock, never the machine's real keychain.
func TestKeychainFilesByProjectID(t *testing.T) {
	if realKeychain {
		t.Skip("the mock would replace the real keychain for the rest of the run")
	}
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

// openRealHome opens a store in home, then gives HOME back: macOS looks for the login
// keychain under $HOME, and an empty one leaves every save waiting.
func openRealHome(t *testing.T, home string, k projects.Secrets) projects.Store {
	t.Helper()
	real := os.Getenv("HOME")
	s := open(t, home, k)
	os.Setenv("HOME", real)
	return s
}

// The OS keychain itself (Credential Manager, macOS Keychain), through the store. CI only.
func TestRealKeychain(t *testing.T) {
	if !realKeychain {
		t.Skip("set NEXUSQL_KEYCHAIN_TEST=1 to use this machine's real keychain")
	}
	home := t.TempDir()
	s := openRealHome(t, home, projects.Keychain())
	if s.PasswordsIn() != projects.InKeychain {
		t.Fatal("no keychain answered")
	}
	p, err := s.Create(fmt.Sprintf("ci %d", os.Getpid()), withPassword, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = projects.Keychain().Delete(p.ID) })
	if fileHas(t, home, "s3cr") {
		t.Fatal("projects.json holds the password")
	}
	if got, _ := openRealHome(t, home, projects.Keychain()).Get(p.ID); got.URI != withPassword {
		t.Fatalf("read back %q", got.URI)
	}
	if err := s.Delete(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := projects.Keychain().Get(p.ID); !errors.Is(err, projects.ErrNoSecret) {
		t.Fatalf("after delete: %v", err)
	}

	// Credential Manager caps an entry at 2560 bytes: a longer URI falls back to the file.
	long := withPassword + "&application_name=" + strings.Repeat("x", 3000)
	big, err := s.Create(fmt.Sprintf("ci long %d", os.Getpid()), long, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = projects.Keychain().Delete(big.ID) })
	if got, _ := openRealHome(t, home, nil).Get(big.ID); got.URI != long && s.PasswordsIn() == projects.InFile {
		t.Fatal("a refused long URI was lost instead of kept in the file")
	}
	t.Logf("long URI: passwords in %s", s.PasswordsIn())
}
