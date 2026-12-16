package lifecycle_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/lifecycle"
	"github.com/knnedy/nexusql/internal/selfupdate"
)

// github is a fake GitHub whose latest release is tag; checks counts how often it was asked.
type github struct {
	tag    string
	down   bool
	checks int
}

func (g *github) updater(t *testing.T) selfupdate.Updater {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "nexusql", Mode: 0o755, Size: 3})
	_, _ = tw.Write([]byte("new"))
	tw.Close()
	gz.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case g.down:
			http.Error(w, "down", http.StatusBadGateway)
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			g.checks++
			fmt.Fprintf(w, `{"tag_name": %q}`, g.tag)
		case strings.HasSuffix(r.URL.Path, "/checksums.txt"):
			fmt.Fprintf(w, "%x  nexusql_%s_linux_amd64.tar.gz\n", sha256.Sum256(buf.Bytes()), strings.TrimPrefix(g.tag, "v"))
		default:
			w.Write(buf.Bytes())
		}
	}))
	t.Cleanup(srv.Close)
	return selfupdate.Updater{API: srv.URL, Download: srv.URL, GOOS: "linux", GOARCH: "amd64"}
}

type setup struct {
	opts lifecycle.Options
	now  time.Time
	exe  string
}

func start(t *testing.T, g *github, version string) (*setup, *lifecycle.Manager) {
	s := &setup{now: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), exe: filepath.Join(t.TempDir(), "nexusql")}
	if err := os.WriteFile(s.exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.opts = lifecycle.Options{Version: version, Exe: s.exe, File: filepath.Join(t.TempDir(), "state", "updates.json"),
		Updater: g.updater(t), Now: func() time.Time { return s.now }}
	return s, lifecycle.New(s.opts)
}

// settled is the status once a check that it started has answered.
func settled(t *testing.T, m *lifecycle.Manager) lifecycle.Status {
	t.Helper()
	for range 200 {
		if st := m.Status(context.Background()); !st.Checking {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the check never answered")
	return lifecycle.Status{}
}

func TestAnswersBeforeGitHubDoes(t *testing.T) {
	_, m := start(t, &github{tag: "v1.3.0"}, "1.2.0")
	if st := m.Status(context.Background()); !st.Checking || st.Update || st.Version != "1.2.0" {
		t.Errorf("first answer %+v", st)
	}
	if st := settled(t, m); !st.Update {
		t.Errorf("after the check %+v", st)
	}
}

func TestChecksOnceADayAcrossRestarts(t *testing.T) {
	g := &github{tag: "v1.3.0"}
	s, m := start(t, g, "1.2.0")
	if st := settled(t, m); !st.Update || st.Latest != "1.3.0" || st.Version != "1.2.0" || !st.CanInstall || !st.Check || st.CheckedAt == nil {
		t.Errorf("status %+v", st)
	}
	settled(t, m)
	s.now = s.now.Add(23 * time.Hour)
	if st := settled(t, lifecycle.New(s.opts)); !st.Update || g.checks != 1 {
		t.Errorf("after a restart: %+v, asked %d times, want once", st, g.checks)
	}
	s.now = s.now.Add(2 * time.Hour)
	if settled(t, m); g.checks != 2 {
		t.Errorf("the next day: asked %d times, want 2", g.checks)
	}
}

func TestTurnedOffItNeverAsks(t *testing.T) {
	g := &github{tag: "v1.3.0"}
	s, m := start(t, g, "1.2.0")
	if err := m.SetCheck(false); err != nil {
		t.Fatal(err)
	}
	if st := settled(t, lifecycle.New(s.opts)); st.Check || st.Update || g.checks != 0 {
		t.Errorf("status %+v after %d checks", st, g.checks)
	}
}

func TestNothingToOffer(t *testing.T) {
	for version, checks := range map[string]int{"1.3.0": 1, "1.4.0": 1, "1.10.0": 1, "dev": 0} {
		g := &github{tag: "v1.3.0"}
		_, m := start(t, g, version)
		if st := settled(t, m); st.Update || g.checks != checks {
			t.Errorf("%s: %+v after %d checks, want %d", version, st, g.checks, checks)
		}
	}
}

func TestOfflineIsQuietAndTriesAgainLater(t *testing.T) {
	g := &github{tag: "v1.3.0", down: true}
	s, m := start(t, g, "1.2.0")
	if st := settled(t, m); st.Update || st.CheckedAt != nil {
		t.Errorf("offline: %+v", st)
	}
	g.down = false
	if settled(t, m); g.checks != 0 {
		t.Error("asked again at once")
	}
	s.now = s.now.Add(time.Hour)
	if st := settled(t, m); !st.Update {
		t.Errorf("back online: %+v", st)
	}
}

func TestUpdateReplacesTheBinaryThenRestarts(t *testing.T) {
	_, m := start(t, &github{tag: "v1.3.0"}, "1.2.0")
	s2, m2 := start(t, &github{tag: "v1.3.0", down: true}, "1.2.0")
	if err := m2.Update(context.Background()); err == nil || m2.Restarting() {
		t.Errorf("a failed download: %v, restarting %v", err, m2.Restarting())
	}
	if b, _ := os.ReadFile(s2.exe); string(b) != "old" {
		t.Errorf("a failed download left %q", b)
	}

	if err := m.Update(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-m.Done():
	default:
		t.Error("the server was not told to stop")
	}
	if !m.Restarting() {
		t.Error("stopped without restarting")
	}
	if err := m.Update(context.Background()); !errors.Is(err, lifecycle.ErrStopping) {
		t.Errorf("a second update while restarting: %v", err)
	}
}

func TestQuitStopsForGood(t *testing.T) {
	_, m := start(t, &github{tag: "v1.3.0"}, "1.2.0")
	m.Quit()
	m.Quit() // a double click
	<-m.Done()
	if m.Restarting() {
		t.Error("quit restarts")
	}
}

func TestAFolderItCannotWriteGivesTheCommand(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs Unix modes and a plain user")
	}
	s, m := start(t, &github{tag: "v1.3.0"}, "1.2.0")
	dir := filepath.Dir(s.exe)
	os.Chmod(dir, 0o500)
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if st := settled(t, m); st.CanInstall || st.Command != "sudo nexusql update" {
		t.Errorf("status %+v", st)
	}
}
