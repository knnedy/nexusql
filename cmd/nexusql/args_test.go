package main

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/knnedy/nexusql/internal/config"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func TestAWordIsAFileWhenItLooksLikeOne(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.WriteFile(filepath.Join(dir, "shop"), nil, 0o600) // no extension, but there

	for arg, want := range map[string]bool{
		"./app.db": true, "app.db": true, "data/app": true, `C:\data\app`: true,
		"app.sqlite": true, "app.sqlite3": true, "app.db3": true, "shop": true,
		"udpate": false, "help": false, "": false,
	} {
		if got := isFileArg(arg); got != want {
			t.Errorf("isFileArg(%q) = %v, want %v", arg, got, want)
		}
	}
}

func TestTheOpenLinkKeepsTheToken(t *testing.T) {
	for _, c := range []struct{ base, token, open, want string }{
		{"http://127.0.0.1:7080/", "", "", "http://127.0.0.1:7080/"},
		{"http://127.0.0.1:7080/", "", "p1", "http://127.0.0.1:7080/?open=p1"},
		{"http://127.0.0.1:7080/", "tk", "", "http://127.0.0.1:7080/?token=tk"},
		{"https://0.0.0.0:7080/", "tk", "p1", "https://0.0.0.0:7080/?token=tk&open=p1"},
	} {
		if got := studioLink(c.base, c.token, c.open); got != c.want {
			t.Errorf("studioLink(%q, %q) = %q, want %q", c.token, c.open, got, c.want)
		}
	}
}

func TestAMissingFileNamesTheDatabasesBesideIt(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &db.ConnectError{Reason: db.ReasonNoFile, Err: errors.New("web wording"), Nearby: []string{"shop.db", "shop-old.db"}})
	got := openError("/data/shpo.db", err)
	want := "no SQLite database at /data/shpo.db\n  beside it: shop.db, shop-old.db"
	if runtime.GOOS != "windows" && got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if got := openError("/data/x.db", errors.New("not a database")); got != "not a database" {
		t.Fatalf("other errors: %q", got)
	}
}

// Locally NexusQL hands the token to the browser it opens, and shows a plain address; the
// token link is shown only when nobody else will carry it (no browser, or an exposed server).
func TestStartupLinks(t *testing.T) {
	local := config.Config{Host: "127.0.0.1", Port: "7080", Token: "tk"}
	exposed := config.Config{Host: "0.0.0.0", Port: "7080", Token: "tk", Expose: true}
	dev := config.Config{Host: "127.0.0.1", Port: "7080", IsDev: true}
	for _, c := range []struct {
		name          string
		cfg           config.Config
		open          string
		browser       bool
		shown, opened string
	}{
		{"local", local, "", true, "http://127.0.0.1:7080/", "http://127.0.0.1:7080/?token=tk"},
		{"local file", local, "p1", true, "http://127.0.0.1:7080/", "http://127.0.0.1:7080/?token=tk&open=p1"},
		{"no browser", local, "", false, "http://127.0.0.1:7080/?token=tk", ""},
		{"exposed", exposed, "", true, "http://0.0.0.0:7080/?token=tk", ""},
		{"exposed file", exposed, "p1", true, "http://0.0.0.0:7080/?token=tk&open=p1", "http://0.0.0.0:7080/?token=tk&open=p1"},
		// Next's dev server serves the edited pages; air restarts the API on every edit.
		{"development", dev, "", true, "http://localhost:3000/", ""},
		{"development file", dev, "p1", true, "http://localhost:3000/?open=p1", "http://localhost:3000/?open=p1"},
	} {
		shown, opened := startupLinks(c.cfg, c.open, c.browser)
		if shown != c.shown || opened != c.opened {
			t.Errorf("%s: shown %q opened %q, want %q and %q", c.name, shown, opened, c.shown, c.opened)
		}
	}
}

// Output sent to a file or a pipe holds the words without the color codes.
func TestBannerWithoutATerminal(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "")
	var out bytes.Buffer
	printBanner(&out, config.Config{Host: "127.0.0.1", Port: "7080"}, "http://127.0.0.1:7080/", true)
	if got := out.String(); strings.Contains(got, "\x1b") || !strings.Contains(got, "running at  http://127.0.0.1:7080/  opened in your browser") {
		t.Errorf("banner:\n%q", got)
	}
}
