package sqlite

import (
	"testing"
)

// Paths per OS in slash form; Windows can't be exercised through Connect on Linux.
func TestFilePathPerOS(t *testing.T) {
	for _, c := range []struct {
		goos, home, rest, want string
	}{
		{"linux", "/home/you", "/srv/app.db", "/srv/app.db"},
		{"linux", "/home/you", "~/app.db", "/home/you/app.db"},
		{"linux", "/home/you", `/srv/odd\name.db`, `/srv/odd\name.db`},
		{"darwin", "/Users/you", "~", "/Users/you"},
		{"windows", `C:\Users\you`, "/C:/data/app.db", "C:/data/app.db"},
		{"windows", `C:\Users\you`, "C:/data/app.db", "C:/data/app.db"},
		{"windows", `C:\Users\you`, `C:\data\app.db`, "C:/data/app.db"},
		{"windows", `C:\Users\you`, "/c:/data/app.db", "c:/data/app.db"},
		{"windows", `C:\Users\you`, "~/app.db", "C:/Users/you/app.db"},
		{"windows", `C:\Users\you`, `\\server\share\app.db`, "//server/share/app.db"},
	} {
		got, err := filePath(c.rest, c.goos, c.home)
		if err != nil || got != c.want {
			t.Errorf("%s %q: got %q, %v; want %q", c.goos, c.rest, got, err, c.want)
		}
	}
}

func TestFilePathMustBeAbsolute(t *testing.T) {
	for _, c := range []struct{ goos, rest string }{
		{"linux", "app.db"},
		{"linux", "C:/data/app.db"},
		{"linux", "~other/app.db"},
		{"windows", "/data/app.db"},
		{"windows", "data/app.db"},
		{"windows", "1:/data/app.db"},
	} {
		if got, err := filePath(c.rest, c.goos, "/home/you"); err == nil {
			t.Errorf("%s %q: want an error, got %q", c.goos, c.rest, got)
		}
	}
}

func TestURIPathKeepsWindowsDrivesAbsolute(t *testing.T) {
	for _, c := range []struct{ goos, path, want string }{
		{"windows", `C:\data\my app.db`, "/C:/data/my%20app.db"},
		{"windows", `\\server\share\app.db`, "//server/share/app.db"},
		{"linux", "/srv/my app.db", "/srv/my%20app.db"},
		{"linux", `/srv/odd\name.db`, "/srv/odd%5Cname.db"},
	} {
		if got := uriPath(c.path, c.goos); got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.goos, c.path, got, c.want)
		}
	}
}

func TestDistance(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"kitten", "sitting", 3}, {"shpo.db", "shop.db", 2}, {"abc", "", 3}, {"", "ab", 2}, {"same", "same", 0}} {
		if got := distance(c.a, c.b); got != c.want {
			t.Errorf("distance(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
