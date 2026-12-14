package selfupdate_test

import (
	"archive/tar"
	"archive/zip"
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
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/selfupdate"
)

// release is a fake GitHub: the latest tag, its archive and checksums.txt.
type release struct {
	tag      string
	archives map[string][]byte // file name -> bytes
	badSum   bool
	hits     []string
}

func (r *release) serve(t *testing.T) selfupdate.Updater {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.hits = append(r.hits, req.URL.Path)
		if req.URL.Path == "/api/releases/latest" {
			fmt.Fprintf(w, `{"tag_name": %q}`, r.tag)
			return
		}
		name := strings.TrimPrefix(req.URL.Path, "/download/"+r.tag+"/")
		if name == "checksums.txt" {
			for n, b := range r.archives {
				sum := sha256.Sum256(b)
				if r.badSum {
					sum[0] ^= 1
				}
				fmt.Fprintf(w, "%x  %s\n", sum, n)
			}
			return
		}
		b, ok := r.archives[name]
		if !ok {
			http.NotFound(w, req)
			return
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return selfupdate.Updater{API: srv.URL + "/api", Download: srv.URL + "/download", GOOS: "linux", GOARCH: "amd64"}
}

func tarGz(t *testing.T, name, body string) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range [][2]string{{"README.md", "readme"}, {name, body}} {
		if err := tw.WriteHeader(&tar.Header{Name: f[0], Mode: 0o755, Size: int64(len(f[1]))}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(f[1]))
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func zipped(t *testing.T, name, body string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(body))
	zw.Close()
	return buf.Bytes()
}

// installed puts a fake current binary in its own folder and returns its path.
func installed(t *testing.T, name string) string {
	exe := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(exe, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func read(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUpdateReplacesTheBinaryWithTheLatestRelease(t *testing.T) {
	r := &release{tag: "v0.5.0", archives: map[string][]byte{
		"nexusql_0.5.0_linux_amd64.tar.gz": tarGz(t, "nexusql", "new binary"),
	}}
	u := r.serve(t)
	exe := installed(t, "nexusql")

	res, err := u.Update(context.Background(), "0.4.0", exe)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Updated || res.From != "0.4.0" || res.To != "0.5.0" {
		t.Fatalf("result %+v", res)
	}
	if got := read(t, exe); got != "new binary" {
		t.Fatalf("binary holds %q", got)
	}
	if info, _ := os.Stat(exe); info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("new binary is not executable: %v", info.Mode())
	}
	if entries, _ := os.ReadDir(filepath.Dir(exe)); len(entries) != 1 {
		t.Fatalf("left beside the binary: %v", entries)
	}
}

func TestUpdateOnWindowsUsesTheZipAndMovesTheRunningBinaryAside(t *testing.T) {
	r := &release{tag: "v0.5.0", archives: map[string][]byte{
		"nexusql_0.5.0_windows_amd64.zip": zipped(t, "nexusql.exe", "new binary"),
	}}
	u := r.serve(t)
	u.GOOS = "windows"
	exe := installed(t, "nexusql.exe")

	if _, err := u.Update(context.Background(), "0.4.0", exe); err != nil {
		t.Fatal(err)
	}
	if got := read(t, exe); got != "new binary" {
		t.Fatalf("binary holds %q", got)
	}
	// Windows cannot delete a running program; the next start clears it.
	if got := read(t, exe+".old"); got != "old binary" {
		t.Fatalf("old binary %q", got)
	}
	selfupdate.Cleanup(exe)
	if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
		t.Fatalf("Cleanup left %s.old: %v", exe, err)
	}
}

func TestUpdateLeavesTheBinaryAloneWhenItIsCurrent(t *testing.T) {
	r := &release{tag: "v0.4.0"}
	u := r.serve(t)
	exe := installed(t, "nexusql")

	res, err := u.Update(context.Background(), "0.4.0", exe)
	if err != nil || res.Updated || res.To != "0.4.0" {
		t.Fatalf("result %+v, %v", res, err)
	}
	if len(r.hits) != 1 {
		t.Fatalf("downloaded anyway: %v", r.hits)
	}
}

func TestUpdateRefusesADownloadThatFailsItsChecksum(t *testing.T) {
	r := &release{tag: "v0.5.0", badSum: true, archives: map[string][]byte{
		"nexusql_0.5.0_linux_amd64.tar.gz": tarGz(t, "nexusql", "new binary"),
	}}
	u := r.serve(t)
	exe := installed(t, "nexusql")

	if _, err := u.Update(context.Background(), "0.4.0", exe); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("err %v, want a checksum error", err)
	}
	if got := read(t, exe); got != "old binary" {
		t.Fatalf("binary holds %q", got)
	}
	if entries, _ := os.ReadDir(filepath.Dir(exe)); len(entries) != 1 {
		t.Fatalf("left beside the binary: %v", entries)
	}
}

func TestUpdateRefusesABuildFromSource(t *testing.T) {
	r := &release{tag: "v0.5.0"}
	u := r.serve(t)
	exe := installed(t, "nexusql")

	if _, err := u.Update(context.Background(), "dev", exe); err == nil || !strings.Contains(err.Error(), "source") {
		t.Fatalf("err %v, want a built-from-source error", err)
	}
	if len(r.hits) != 0 || read(t, exe) != "old binary" {
		t.Fatalf("touched: hits %v", r.hits)
	}
}

func TestAFailedSwapLeavesTheFolderAsItWas(t *testing.T) {
	r := &release{tag: "v0.5.0", archives: map[string][]byte{
		"nexusql_0.5.0_linux_amd64.tar.gz": tarGz(t, "nexusql", "new binary"),
	}}
	u := r.serve(t)
	exe := installed(t, "nexusql")
	os.Remove(exe) // gone mid-update: moving it aside fails

	if _, err := u.Update(context.Background(), "0.4.0", exe); err == nil {
		t.Fatal("updated a binary that is not there")
	}
	if entries, _ := os.ReadDir(filepath.Dir(exe)); len(entries) != 0 {
		t.Fatalf("left behind: %v", entries)
	}
}

func TestUpdateSaysItNeedsAdminForAFolderItCannotWrite(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	r := &release{tag: "v0.5.0", archives: map[string][]byte{
		"nexusql_0.5.0_linux_amd64.tar.gz": tarGz(t, "nexusql", "new binary"),
	}}
	u := r.serve(t)
	exe := installed(t, "nexusql")
	os.Chmod(filepath.Dir(exe), 0o555)
	t.Cleanup(func() { os.Chmod(filepath.Dir(exe), 0o755) })

	if _, err := u.Update(context.Background(), "0.4.0", exe); !errors.Is(err, selfupdate.ErrNeedsAdmin) {
		t.Fatalf("err %v, want ErrNeedsAdmin", err)
	}
	if got := read(t, exe); got != "old binary" {
		t.Fatalf("binary holds %q", got)
	}
}

func TestNewerComparesNumbers(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"1.3.0", "1.2.0", true}, {"1.10.0", "1.9.0", true}, {"1.2.0", "1.2.0", false}, {"1.2.0", "1.3.0", false}, {"2.0.0", "1.9.9", true}, {"1.2.0", "1.2.0-test", false}, {"", "1.2.0", false}} {
		if got := selfupdate.Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestUpdateReportsProgress(t *testing.T) {
	archive := tarGz(t, "nexusql", "new binary")
	u := (&release{tag: "v0.5.0", archives: map[string][]byte{"nexusql_0.5.0_linux_amd64.tar.gz": archive}}).serve(t)
	var done, total int64
	u.Progress = func(d, n int64) { done, total = d, n }
	if _, err := u.Update(context.Background(), "0.4.0", installed(t, "nexusql")); err != nil {
		t.Fatal(err)
	}
	if size := int64(len(archive)); done != size || total != size {
		t.Errorf("progress ended at %d of %d, want %d", done, total, size)
	}
}
