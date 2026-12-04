package config_test

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/knnedy/nexusql/internal/config"
	"github.com/knnedy/nexusql/internal/db"
)

var hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Even on loopback a token is required: another account on the same machine can reach it.
func TestLoadBindsLoopbackByDefault(t *testing.T) {
	cfg, err := config.Load(config.Flags{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr() != "127.0.0.1:7080" || !hex64.MatchString(cfg.Token) {
		t.Fatalf("got addr %q token %q, want 127.0.0.1:7080 and a token", cfg.Addr(), cfg.Token)
	}
}

// The local token is kept, readable by its owner only, so the browser's cookie and bookmarks
// keep working across restarts.
func TestLocalTokenIsKeptAcrossRuns(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".nexusql")
	a, err := config.Load(config.Flags{StateDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	b, err := config.Load(config.Flags{StateDir: dir})
	if err != nil || a.Token != b.Token || !hex64.MatchString(a.Token) {
		t.Fatalf("tokens %q then %q (err %v), want one kept token", a.Token, b.Token, err)
	}
	if info, err := os.Stat(filepath.Join(dir, "token")); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("token file %v (err %v), want mode 0600", info, err)
	}
}

// A token file others can read is made private again; one that is not a token is replaced.
func TestLocalTokenFileIsRepaired(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token")
	kept := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(path, []byte(kept+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(config.Flags{StateDir: dir})
	if err != nil || cfg.Token != kept {
		t.Fatalf("token %q (err %v), want the saved one", cfg.Token, err)
	}
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, want 0600", info.Mode().Perm())
	}
	if err := os.WriteFile(path, []byte("not a token"), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg, err = config.Load(config.Flags{StateDir: dir}); err != nil || !hex64.MatchString(cfg.Token) {
		t.Fatalf("token %q (err %v), want a new one", cfg.Token, err)
	}
}

// An exposed server gets a new token each run, never the kept local one: a link shared once
// must not open it for good.
func TestExposedTokenIsNotTheKeptOne(t *testing.T) {
	dir := t.TempDir()
	local, _ := config.Load(config.Flags{StateDir: dir})
	exposed, err := config.Load(config.Flags{Host: "0.0.0.0", Expose: true, StateDir: dir})
	if err != nil || exposed.Token == local.Token || !hex64.MatchString(exposed.Token) {
		t.Fatalf("exposed token %q (err %v), local %q", exposed.Token, err, local.Token)
	}
}

// The development setup (Next on :3000 calling the API) runs without a local token.
func TestDevelopmentHasNoLocalToken(t *testing.T) {
	t.Setenv("NEXUSQL_ENV", "development")
	if cfg, err := config.Load(config.Flags{StateDir: t.TempDir()}); err != nil || cfg.Token != "" {
		t.Fatalf("token %q (err %v), want none in development", cfg.Token, err)
	}
}

func TestLoadAllowsLoopbackHostsWithoutExpose(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "127.0.0.2", "localhost", "::1"} {
		if _, err := config.Load(config.Flags{Host: host}); err != nil {
			t.Errorf("host %q: %v", host, err)
		}
	}
}

func TestLoadRefusesNonLoopbackWithoutExpose(t *testing.T) {
	for _, host := range []string{"0.0.0.0", "192.168.1.10", "::", "example.com"} {
		if _, err := config.Load(config.Flags{Host: host}); err == nil {
			t.Errorf("host %q: want error without -expose", host)
		}
	}
}

func TestLoadWithExposeGeneratesToken(t *testing.T) {
	a, err := config.Load(config.Flags{Host: "0.0.0.0", Expose: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := config.Load(config.Flags{Host: "0.0.0.0", Expose: true})
	if !hex64.MatchString(a.Token) {
		t.Fatalf("token %q, want 64 hex chars", a.Token)
	}
	if a.Token == b.Token {
		t.Fatal("two runs produced the same token")
	}
}

func TestSQLiteFiles(t *testing.T) {
	dir := t.TempDir()
	notDir := filepath.Join(dir, "file")
	if err := os.WriteFile(notDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		f       config.Flags
		want    db.Options
		wantErr bool
	}{
		{"local, anywhere", config.Flags{}, db.Options{}, false},
		{"local, confined", config.Flags{SQLiteDir: dir}, db.Options{FileRoot: dir}, false},
		{"exposed without a directory", config.Flags{Host: "0.0.0.0", Expose: true}, db.Options{NoFiles: true}, false},
		{"exposed, confined", config.Flags{Host: "0.0.0.0", Expose: true, SQLiteDir: dir}, db.Options{FileRoot: dir}, false},
		{"missing directory", config.Flags{SQLiteDir: filepath.Join(dir, "nope")}, db.Options{}, true},
		{"not a directory", config.Flags{SQLiteDir: notDir}, db.Options{}, true},
	}
	for _, c := range cases {
		cfg, err := config.Load(c.f)
		if (err != nil) != c.wantErr || (err == nil && cfg.Files != c.want) {
			t.Errorf("%s: files %+v err %v, want %+v (error %v)", c.name, cfg.Files, err, c.want, c.wantErr)
		}
	}
}
