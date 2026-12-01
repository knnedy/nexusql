package projects_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/projects"
)

// fakeKeychain is an in-memory keychain; failSet or down make it refuse.
type fakeKeychain struct {
	m       map[string]string
	gets    map[string]int
	failSet bool
	down    bool
}

func newKeychain() *fakeKeychain {
	return &fakeKeychain{m: map[string]string{}, gets: map[string]int{}}
}

func (k *fakeKeychain) Get(id string) (string, error) {
	k.gets[id]++
	if k.down {
		return "", errors.New("no secret service")
	}
	v, ok := k.m[id]
	if !ok {
		return "", projects.ErrNoSecret
	}
	return v, nil
}

func (k *fakeKeychain) Set(id, v string) error {
	if k.down || k.failSet {
		return errors.New("keychain refused")
	}
	k.m[id] = v
	return nil
}

func (k *fakeKeychain) Delete(id string) error {
	if k.down {
		return errors.New("no secret service")
	}
	if _, ok := k.m[id]; !ok {
		return projects.ErrNoSecret
	}
	delete(k.m, id)
	return nil
}

const withPassword = "postgres://shop:s3cr%23t@db.local:5432/shop?sslmode=disable"

func open(t *testing.T, home string, k projects.Secrets) projects.Store {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s, err := projects.NewStore(k)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func fileHas(t *testing.T, home, text string) bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, ".nexusql", "projects.json"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Contains(string(data), text)
}

func TestPasswordsLiveInTheKeychain(t *testing.T) {
	home, k := t.TempDir(), newKeychain()
	s := open(t, home, k)
	if s.PasswordsIn() != projects.InKeychain {
		t.Fatalf("passwords in %q", s.PasswordsIn())
	}
	p, err := s.Create("shop", withPassword, db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("notes", "sqlite:///home/you/notes.db", db.ProviderKindSQLite); err != nil {
		t.Fatal(err)
	}
	if fileHas(t, home, "s3cr") {
		t.Fatal("projects.json holds the password")
	}
	if !fileHas(t, home, "postgres://shop:****@db.local:5432/shop") {
		t.Fatal("projects.json should keep the address, redacted")
	}
	if len(k.m) != 1 {
		t.Fatalf("keychain holds %d entries, want only the one with a password", len(k.m))
	}

	again := open(t, home, k) // a later run
	got, err := again.Get(p.ID)
	if err != nil || got.URI != withPassword {
		t.Fatalf("reopened URI = %q, %v; want it exactly as given", got.URI, err)
	}
	for range 5 {
		again.List()
	}
	if k.gets[p.ID] > 1 {
		t.Fatalf("read the keychain %d times for one project", k.gets[p.ID])
	}

	if err := again.Delete(p.ID); err != nil {
		t.Fatal(err)
	}
	if len(k.m) != 0 {
		t.Fatal("deleting the project left its password in the keychain")
	}
}

func TestPasswordsSavedBeforeMoveIntoTheKeychain(t *testing.T) {
	home := t.TempDir()
	if _, err := open(t, home, nil).Create("shop", withPassword, db.ProviderKindPostgres); err != nil {
		t.Fatal(err)
	}
	if !fileHas(t, home, "s3cr") {
		t.Fatal("setup: without a keychain the password stays in the file")
	}
	k := newKeychain()
	s := open(t, home, k)
	if fileHas(t, home, "s3cr") || len(k.m) != 1 {
		t.Fatal("the saved password did not move into the keychain")
	}
	if got := s.List()[0].URI; got != withPassword {
		t.Fatalf("URI after the move = %q", got)
	}
}

func TestWithoutAWorkingKeychainPasswordsStayInTheFile(t *testing.T) {
	for name, k := range map[string]*fakeKeychain{
		"none answers":   {m: map[string]string{}, gets: map[string]int{}, down: true},
		"writes refused": {m: map[string]string{}, gets: map[string]int{}, failSet: true},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			s := open(t, home, k)
			if k.down && s.PasswordsIn() != projects.InFile {
				t.Fatal("a keychain that does not answer should be known before the first save")
			}
			p, err := s.Create("shop", withPassword, db.ProviderKindPostgres)
			if err != nil {
				t.Fatal(err)
			}
			if s.PasswordsIn() != projects.InFile {
				t.Fatalf("passwords in %q, want the file", s.PasswordsIn())
			}
			if got, _ := open(t, home, k).Get(p.ID); got.URI != withPassword {
				t.Fatalf("URI = %q", got.URI)
			}
		})
	}
}

func TestALostKeychainEntryLeavesTheRedactedAddress(t *testing.T) {
	home, k := t.TempDir(), newKeychain()
	p, err := open(t, home, k).Create("shop", withPassword, db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	delete(k.m, p.ID) // the user cleared it in their keychain app
	got, err := open(t, home, k).Get(p.ID)
	if err != nil || got.URI != "postgres://shop:****@db.local:5432/shop?sslmode=disable" {
		t.Fatalf("got %q, %v", got.URI, err)
	}
}

// stuckKeychain never answers, like a locked keychain waiting on an unlock prompt.
// With reads set it answers reads and sticks on writes, as macOS did in CI.
type stuckKeychain struct {
	release chan struct{}
	reads   bool
}

func (k stuckKeychain) Get(string) (string, error) {
	if !k.reads {
		<-k.release
	}
	return "", projects.ErrNoSecret
}
func (k stuckKeychain) Set(string, string) error { <-k.release; return nil }
func (k stuckKeychain) Delete(string) error      { <-k.release; return nil }

func TestAKeychainThatNeverAnswersCannotHangASave(t *testing.T) {
	for _, reads := range []bool{false, true} {
		t.Run(map[bool]string{false: "nothing answers", true: "only writes stick"}[reads], func(t *testing.T) {
			stuckSave(t, stuckKeychain{release: make(chan struct{}), reads: reads})
		})
	}
}

func stuckSave(t *testing.T, stuck stuckKeychain) {
	t.Cleanup(func() { close(stuck.release) })
	done := make(chan projects.PasswordPlace, 1)
	go func() {
		s := open(t, t.TempDir(), projects.WithTimeout(stuck, 50*time.Millisecond))
		if _, err := s.Create("shop", withPassword, db.ProviderKindPostgres); err != nil {
			t.Error(err)
		}
		done <- s.PasswordsIn()
	}()
	select {
	case place := <-done:
		if place != projects.InFile {
			t.Fatalf("passwords in %q, want the file", place)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("opening the store and saving waited on the keychain")
	}
}

func TestATimedKeychainPassesAnswersThrough(t *testing.T) {
	k := newKeychain()
	timed := projects.WithTimeout(k, time.Second)
	if err := timed.Set("p1", withPassword); err != nil {
		t.Fatal(err)
	}
	if got, err := timed.Get("p1"); err != nil || got != withPassword {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := timed.Get("nope"); !errors.Is(err, projects.ErrNoSecret) {
		t.Fatalf("missing: %v", err)
	}
	if err := timed.Delete("p1"); err != nil || len(k.m) != 0 {
		t.Fatalf("delete: %v", err)
	}
}
