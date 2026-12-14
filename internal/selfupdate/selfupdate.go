// Package selfupdate replaces the running nexusql binary with the latest GitHub release.
package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrNeedsAdmin means the binary's folder is not writable by this user (e.g. /usr/local/bin).
var ErrNeedsAdmin = errors.New("no permission to replace the binary")

// maxArchive bounds a download; releases are around 10 MB.
const maxArchive = 200 << 20

// Updater fetches releases. API and Download are GitHub's, unless a test points them elsewhere.
type Updater struct {
	API      string // https://api.github.com/repos/<owner>/<repo>
	Download string // https://github.com/<owner>/<repo>/releases/download
	GOOS     string
	GOARCH   string
	Client   *http.Client
	// Progress, when set, hears how much of the archive has arrived; total is 0 if unknown.
	Progress func(done, total int64)
}

// GitHub is the updater for NexusQL's own releases on this OS and architecture.
func GitHub() Updater {
	return Updater{
		API:      "https://api.github.com/repos/knnedy/nexusql",
		Download: "https://github.com/knnedy/nexusql/releases/download",
		GOOS:     runtime.GOOS,
		GOARCH:   runtime.GOARCH,
	}
}

// Result says what Update did; To is the latest version either way.
type Result struct {
	From, To string
	Updated  bool
}

// Update replaces exe with the latest release when current is older. current is a
// version without the leading v, as the release build stamps it.
func (u Updater) Update(ctx context.Context, current, exe string) (Result, error) {
	if !Released(current) {
		return Result{}, errors.New("this nexusql was built from source; update it with git pull and make build")
	}
	latest, err := u.Latest(ctx)
	if err != nil {
		return Result{}, err
	}
	tag := "v" + latest
	res := Result{From: current, To: latest}
	if !Newer(latest, current) {
		return res, nil
	}

	name, inside := u.asset(res.To)
	archive, err := u.fetch(ctx, u.Download+"/"+tag+"/"+name, maxArchive, u.Progress)
	if err != nil {
		return res, err
	}
	sums, err := u.get(ctx, u.Download+"/"+tag+"/checksums.txt", 1<<20)
	if err != nil {
		return res, err
	}
	if err := verify(archive, sums, name); err != nil {
		return res, err
	}
	bin, err := extract(archive, name, inside)
	if err != nil {
		return res, err
	}
	if err := u.replace(exe, bin); err != nil {
		return res, err
	}
	res.Updated = true
	return res, nil
}

// Cleanup removes the binary an update on Windows had to leave behind.
func Cleanup(exe string) { _ = os.Remove(exe + ".old") }

// Released reports whether version is a release build's, which an update can replace.
func Released(version string) bool { return version != "dev" && version != "" }

// Newer reports whether version a is later than b, comparing numbers: 1.10.0 is after 1.9.0.
func Newer(a, b string) bool { return slices.Compare(numbers(a), numbers(b)) > 0 }

func numbers(version string) []int {
	core, _, _ := strings.Cut(version, "-")
	var out []int
	for part := range strings.SplitSeq(core, ".") {
		n, _ := strconv.Atoi(part)
		out = append(out, n)
	}
	return out
}

// Latest is the newest release's version, without the leading v.
func (u Updater) Latest(ctx context.Context) (string, error) {
	body, err := u.get(ctx, u.API+"/releases/latest", 1<<20)
	if err != nil {
		return "", err
	}
	var r struct {
		Tag string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &r); err != nil || r.Tag == "" {
		return "", fmt.Errorf("read the latest release: %v", err)
	}
	return strings.TrimPrefix(r.Tag, "v"), nil
}

// asset names the release archive for this platform and the binary inside it.
func (u Updater) asset(version string) (name, inside string) {
	base := fmt.Sprintf("nexusql_%s_%s_%s", version, u.GOOS, u.GOARCH)
	if u.GOOS == "windows" {
		return base + ".zip", "nexusql.exe"
	}
	return base + ".tar.gz", "nexusql"
}

func (u Updater) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	return u.fetch(ctx, url, limit, nil)
}

func (u Updater) fetch(ctx context.Context, url string, limit int64, progress func(done, total int64)) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "nexusql-updater")
	client := u.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Minute}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, resp.Status)
	}
	body := io.LimitReader(resp.Body, limit)
	if progress != nil {
		body = io.TeeReader(body, &meter{total: max(resp.ContentLength, 0), report: progress})
	}
	return io.ReadAll(body)
}

// meter reports the bytes written to it.
type meter struct {
	done, total int64
	report      func(done, total int64)
}

func (m *meter) Write(p []byte) (int, error) {
	m.done += int64(len(p))
	m.report(m.done, m.total)
	return len(p), nil
}

func verify(archive, sums []byte, name string) error {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && f[1] == name {
			got := sha256.Sum256(archive)
			if hex.EncodeToString(got[:]) != f[0] {
				return fmt.Errorf("%s failed its checksum; nothing was changed", name)
			}
			return nil
		}
	}
	return fmt.Errorf("checksums.txt does not list %s", name)
}

func extract(archive []byte, name, inside string) ([]byte, error) {
	if strings.HasSuffix(name, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if f.Name == inside {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, maxArchive))
			}
		}
		return nil, fmt.Errorf("%s holds no %s", name, inside)
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s holds no %s", name, inside)
		}
		if err != nil {
			return nil, err
		}
		if h.Name == inside {
			return io.ReadAll(io.LimitReader(tr, maxArchive))
		}
	}
}

// replace swaps bin in for exe. The running binary moves aside first, which Windows
// allows where deleting or overwriting it is not; it comes back if the swap fails.
func (u Updater) replace(exe string, bin []byte) error {
	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, ".nexusql-update-*")
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("%w in %s", ErrNeedsAdmin, dir)
		}
		return err
	}
	_, err = tmp.Write(bin)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o755)
	}
	if err == nil {
		err = os.Rename(exe, exe+".old")
	}
	if err == nil {
		if err = os.Rename(tmp.Name(), exe); err != nil {
			_ = os.Rename(exe+".old", exe)
		}
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if u.GOOS != "windows" {
		Cleanup(exe)
	}
	return nil
}
