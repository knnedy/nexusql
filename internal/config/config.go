// Package config turns command-line flags and environment into runtime settings.
package config

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// Flags are the raw command-line values.
type Flags struct {
	Host   string
	Port   string
	Expose bool // explicit opt-in to bind a non-loopback interface
	// SQLiteDir confines SQLite files to one directory; required to use them when exposed.
	SQLiteDir string
	// StateDir keeps the local access token between runs (~/.nexusql); "" makes one per run.
	StateDir string
	// TLSCert and TLSKey serve HTTPS with the user's certificate instead of a made one.
	TLSCert, TLSKey string
}

// Config is the validated runtime configuration.
type Config struct {
	Host   string
	Port   string
	IsDev  bool
	Expose bool
	Token  string // required on every request; none only in development
	Files  db.Options
	// TLS serves HTTPS; always set when exposed. Fingerprint identifies its certificate.
	TLS         *tls.Config
	Fingerprint string
}

// Load validates flags; binding beyond loopback requires Expose and yields a token.
func Load(f Flags) (Config, error) {
	cfg := Config{
		Host:   "127.0.0.1",
		Port:   "7080",
		IsDev:  os.Getenv("NEXUSQL_ENV") == "development",
		Expose: f.Expose,
	}
	if f.Host != "" {
		cfg.Host = f.Host
	}
	if f.Port != "" {
		cfg.Port = f.Port
	}

	if !IsLoopback(cfg.Host) && !f.Expose {
		return Config{}, fmt.Errorf(
			"refusing to bind %s: it is reachable from other machines and NexusQL has full database access; pass -expose to allow it (an access token will be required)",
			cfg.Host)
	}

	switch {
	case f.SQLiteDir != "":
		dir, err := filepath.Abs(f.SQLiteDir)
		if err != nil {
			return Config{}, fmt.Errorf("-sqlite-dir: %w", err)
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return Config{}, fmt.Errorf("-sqlite-dir %s is not an existing directory", f.SQLiteDir)
		}
		cfg.Files.FileRoot = dir
	case f.Expose: // anyone with the token could otherwise open any file
		cfg.Files.NoFiles = true
	}

	var err error
	switch {
	case f.Expose: // new each run: a link shared once must not open it for good
		cfg.Token, err = newToken()
	case cfg.IsDev: // Next's dev server on :3000 calls the API
	case f.StateDir != "":
		cfg.Token, err = keptToken(filepath.Join(f.StateDir, "token"))
	default:
		cfg.Token, err = newToken()
	}
	if err != nil {
		return Config{}, fmt.Errorf("access token: %w", err)
	}
	if cfg.TLS, err = loadTLS(f); err != nil {
		return Config{}, fmt.Errorf("https: %w", err)
	}
	cfg.Fingerprint = fingerprint(cfg.TLS)
	return cfg, nil
}

func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// keptToken reads the local token at path, made private to its owner, or saves a new one there.
// Another account on the machine can reach loopback, but not this file or the browser's cookie.
func keptToken(path string) (string, error) {
	if data, err := os.ReadFile(path); err == nil {
		if t := strings.TrimSpace(string(data)); isToken(t) {
			return t, os.Chmod(path, 0o600)
		}
	}
	t, err := newToken()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	_ = os.Remove(tmp) // WriteFile would keep an old file's looser mode
	if err := os.WriteFile(tmp, []byte(t+"\n"), 0o600); err != nil {
		return "", err
	}
	return t, os.Rename(tmp, path)
}

func isToken(s string) bool {
	_, err := hex.DecodeString(s)
	return len(s) == 64 && err == nil && strings.ToLower(s) == s
}

// IsLoopback reports whether host only accepts connections from this machine.
func IsLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Addr is the listen address.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, c.Port)
}

// URL is path on this server, https when TLS is on.
func (c Config) URL(path string) string {
	scheme := "http"
	if c.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Addr() + path
}
