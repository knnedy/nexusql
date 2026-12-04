package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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
