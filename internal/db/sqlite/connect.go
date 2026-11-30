package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/knnedy/nexusql/internal/db"
)

type provider struct {
	conn     *sql.DB
	inMemory bool // its one connection is the database; never close it early
	confined bool // the console may not reach other files (ATTACH, VACUUM INTO)
}

func init() {
	db.Register(db.ProviderKindSQLite, ConnectWith)
	db.RegisterExporter(db.ProviderKindSQLite, exporter{})
}

// Connect opens a SQLite database file and returns a db.Provider
// implementation backed by it. uri is expected in the form
// "sqlite:///absolute/path/to/file.db", or "sqlite://:memory:" for an
// ephemeral in-memory database.
func Connect(ctx context.Context, uri string) (db.Provider, error) {
	return ConnectWith(ctx, uri, db.Options{})
}

// ConnectWith is Connect with file access limited by opts. Only an existing file
// opens, unless opts.CreateFile asks for a new one (which must not exist yet).
func ConnectWith(ctx context.Context, uri string, opts db.Options) (db.Provider, error) {
	path, err := extractPath(uri)
	if err != nil {
		return nil, err
	}
	if path != ":memory:" {
		if err := allowed(path, opts); err != nil {
			return nil, err
		}
		_, statErr := os.Stat(path)
		switch {
		case opts.CreateFile && statErr == nil:
			return nil, fmt.Errorf("a file already exists at %s; connect to it instead of creating a new database", path)
		case !opts.CreateFile && errors.Is(statErr, fs.ErrNotExist):
			return nil, missing(path)
		}
	}

	conn, err := sql.Open("sqlite", dsn(path, opts.CreateFile))
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// SQLite only supports one writer at a time; a single connection avoids
	// "database is locked" errors under concurrent access from this process.
	conn.SetMaxOpenConns(1)

	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return &provider{conn: conn, inMemory: path == ":memory:", confined: opts.Confined()}, nil
}

// MaxNearby caps the database files a missing-file error lists.
const MaxNearby = 8

// missing explains a path with no file: the folder is missing too, or these database files sit beside it.
func missing(path string) error {
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return &db.ConnectError{Reason: db.ReasonNoFolder, Err: fmt.Errorf("no folder at %s; check the path", dir)}
	}
	var nearby []string
	for _, e := range entries {
		if e.Type().IsRegular() && isDatabaseName(e.Name()) {
			nearby = append(nearby, e.Name())
		}
	}
	slices.SortFunc(nearby, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	if len(nearby) > 1 { // the likeliest typo first, the rest by name
		want := strings.ToLower(filepath.Base(path))
		best := 0
		for i, n := range nearby {
			if distance(strings.ToLower(n), want) < distance(strings.ToLower(nearby[best]), want) {
				best = i
			}
		}
		first := nearby[best]
		nearby = append([]string{first}, slices.Delete(nearby, best, best+1)...)
	}
	return &db.ConnectError{
		Reason: db.ReasonNoFile,
		Err:    fmt.Errorf("no SQLite database at %s; check the path, or create a new database there", path),
		Nearby: nearby[:min(len(nearby), MaxNearby)],
	}
}

// distance is the edit distance between a and b, by byte.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

func isDatabaseName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".db", ".sqlite", ".sqlite3", ".db3":
		return true
	}
	return false
}

// allowed checks path against opts, resolving symlinks so a link inside the
// root cannot point outside it.
func allowed(path string, opts db.Options) error {
	if opts.NoFiles {
		return errors.New("SQLite files are disabled while NexusQL is exposed; start it with -sqlite-dir to allow a directory")
	}
	if opts.FileRoot == "" {
		return nil
	}
	root, err := filepath.EvalSymlinks(opts.FileRoot)
	if err != nil {
		return fmt.Errorf("sqlite directory: %w", err)
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(filepath.Clean(path)))
	if err != nil {
		return fmt.Errorf("sqlite path: %w", err)
	}
	real := filepath.Join(dir, filepath.Base(path))
	if resolved, err := filepath.EvalSymlinks(real); err == nil {
		real = resolved // an existing file may itself be a link
	}
	rel, err := filepath.Rel(root, real)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("sqlite path %s is outside the allowed directory %s", path, opts.FileRoot)
	}
	return nil
}

// foreignKeys is set on every new connection: SQLite leaves foreign keys
// unenforced unless each connection turns them on.
const foreignKeys = "PRAGMA foreign_keys = ON"

// dsn opens path as a file: URI (so ? and # stay in the path), enforcing foreign
// keys; mode=rw never creates a file, so a typo cannot leave an empty database.
func dsn(path string, create bool) string {
	mode := "rw"
	if create {
		mode = "rwc"
	}
	if path == ":memory:" {
		return "file::memory:?_pragma=foreign_keys(1)"
	}
	return "file:" + uriPath(path, runtime.GOOS) + "?mode=" + mode + "&_pragma=foreign_keys(1)"
}

// uriPath is path as a file: URI path; a Windows drive gets a leading slash so
// SQLite reads it as absolute.
func uriPath(path, goos string) string {
	if goos == "windows" {
		path = strings.ReplaceAll(path, `\`, "/")
		if hasDrive(path) {
			path = "/" + path
		}
	}
	return (&url.URL{Path: path}).EscapedPath()
}

// extractPath strips the "sqlite://" prefix and returns the file's path. Paths must be
// absolute (or start with ~); ":memory:" is SQLite's in-memory database.
func extractPath(uri string) (string, error) {
	const prefix = "sqlite://"
	if !strings.HasPrefix(uri, prefix) {
		return "", fmt.Errorf("invalid sqlite URI: %s", db.RedactURI(uri))
	}
	rest := strings.TrimPrefix(uri, prefix)
	if rest == ":memory:" {
		return rest, nil
	}
	home, _ := os.UserHomeDir()
	path, err := filePath(rest, runtime.GOOS, home)
	if err != nil {
		return "", err
	}
	return filepath.FromSlash(path), nil
}

// filePath turns what follows sqlite:// into an absolute path in slash form for goos:
// ~ is the home folder; on Windows a drive (C:/, with or without a leading /) or a share.
func filePath(rest, goos, home string) (string, error) {
	if goos == "windows" {
		rest = strings.ReplaceAll(rest, `\`, "/")
	}
	if rest == "~" || strings.HasPrefix(rest, "~/") {
		if home == "" {
			return "", errors.New("sqlite path starts with ~ but this machine has no home folder")
		}
		h := home
		if goos == "windows" {
			h = strings.ReplaceAll(h, `\`, "/")
		}
		rest = strings.TrimSuffix(h, "/") + rest[1:]
	}
	if goos == "windows" {
		if strings.HasPrefix(rest, "/") && hasDrive(rest[1:]) {
			rest = rest[1:]
		}
		if hasDrive(rest) || strings.HasPrefix(rest, "//") {
			return rest, nil
		}
		return "", fmt.Errorf("sqlite path must be absolute, like C:/data/app.db; got %s", rest)
	}
	if !strings.HasPrefix(rest, "/") {
		return "", fmt.Errorf("sqlite path must be absolute, like /home/you/app.db or ~/app.db; got %s", rest)
	}
	return rest, nil
}

// hasDrive reports a path that starts with a drive letter, like C:/.
func hasDrive(p string) bool {
	return len(p) >= 3 && p[1] == ':' && p[2] == '/' && (p[0]|0x20 >= 'a' && p[0]|0x20 <= 'z')
}
func (p *provider) Kind() db.ProviderKind {
	return db.ProviderKindSQLite
}

func (p *provider) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
}
