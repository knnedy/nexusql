package config_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/config"
)

var exposed = config.Flags{Host: "0.0.0.0", Expose: true}

func withState(f config.Flags, dir string) config.Flags {
	f.StateDir = dir
	return f
}

// writeCert saves a throwaway certificate and key, returning their paths and its SHA-256.
func writeCert(t *testing.T) (certFile, keyFile string, sum [32]byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "given"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "c.pem"), filepath.Join(dir, "k.pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile, sha256.Sum256(der)
}

func plainHex(fingerprint string) string {
	return strings.ToLower(strings.ReplaceAll(fingerprint, ":", ""))
}

// An exposed server always speaks HTTPS. Without a certificate it makes one and keeps it, private
// to its owner, so a browser's one-time exception holds across restarts.
func TestExposeServesHTTPSWithAKeptCertificate(t *testing.T) {
	dir := t.TempDir()
	a, err := config.Load(withState(exposed, dir))
	if err != nil || a.TLS == nil || a.Fingerprint == "" {
		t.Fatalf("TLS %v fingerprint %q (err %v), want HTTPS", a.TLS, a.Fingerprint, err)
	}
	b, err := config.Load(withState(exposed, dir))
	if err != nil || b.Fingerprint != a.Fingerprint {
		t.Fatalf("fingerprint %q then %q (err %v), want the kept certificate", a.Fingerprint, b.Fingerprint, err)
	}
	keyFile := filepath.Join(dir, "tls", "key.pem")
	if err := os.Chmod(keyFile, 0o644); err != nil { // loosened by hand: made private again
		t.Fatal(err)
	}
	if _, err := config.Load(withState(exposed, dir)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(keyFile)
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("key file %v (err %v), want mode 0600", info, err)
	}
	if a.URL("/") != "https://0.0.0.0:7080/" {
		t.Fatalf("URL %q, want https", a.URL("/"))
	}
}

// With no home folder there is nowhere to keep one; the run still gets HTTPS.
func TestExposeWithoutStateStillServesHTTPS(t *testing.T) {
	cfg, err := config.Load(exposed)
	if err != nil || cfg.TLS == nil || len(cfg.TLS.Certificates) != 1 {
		t.Fatalf("TLS %v (err %v), want one certificate", cfg.TLS, err)
	}
}

// A kept certificate that no longer loads is replaced rather than stopping the server.
func TestBrokenKeptCertificateIsReplaced(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "tls"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"cert.pem", "key.pem"} {
		if err := os.WriteFile(filepath.Join(dir, "tls", f), []byte("junk"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if cfg, err := config.Load(withState(exposed, dir)); err != nil || cfg.TLS == nil {
		t.Fatalf("TLS %v (err %v), want a new certificate", cfg.TLS, err)
	}
}

// The user's own certificate wins over a made one, and the fingerprint printed is its own.
func TestTLSFlagsUseTheGivenCertificate(t *testing.T) {
	certFile, keyFile, sum := writeCert(t)
	f := withState(exposed, t.TempDir())
	f.TLSCert, f.TLSKey = certFile, keyFile
	cfg, err := config.Load(f)
	if err != nil || cfg.TLS == nil {
		t.Fatalf("TLS %v (err %v)", cfg.TLS, err)
	}
	if plainHex(cfg.Fingerprint) != fmt.Sprintf("%x", sum) {
		t.Fatalf("fingerprint %s, want the given certificate's", cfg.Fingerprint)
	}
	// Locally the flags turn HTTPS on too.
	local := config.Flags{TLSCert: certFile, TLSKey: keyFile, StateDir: t.TempDir()}
	if cfg, err := config.Load(local); err != nil || cfg.TLS == nil || cfg.URL("/") != "https://127.0.0.1:7080/" {
		t.Fatalf("local with flags: URL %q (err %v), want https", cfg.URL("/"), err)
	}
}

func TestTLSFlagsMustLoad(t *testing.T) {
	certFile, keyFile, _ := writeCert(t)
	for name, f := range map[string]config.Flags{
		"cert only":   {Host: "0.0.0.0", Expose: true, TLSCert: certFile},
		"key only":    {Host: "0.0.0.0", Expose: true, TLSKey: keyFile},
		"swapped":     {Host: "0.0.0.0", Expose: true, TLSCert: keyFile, TLSKey: certFile},
		"missing key": {Host: "0.0.0.0", Expose: true, TLSCert: certFile, TLSKey: keyFile + ".no"},
	} {
		if _, err := config.Load(f); err == nil {
			t.Errorf("%s: loaded, want an error", name)
		}
	}
	// A lone flag names its missing partner rather than failing on an empty file name.
	if _, err := config.Load(config.Flags{TLSCert: certFile}); err == nil || !strings.Contains(err.Error(), "go together") {
		t.Errorf("cert only: err %v, want it to say the flags go together", err)
	}
}

// Local use stays plain HTTP on loopback: no certificate warning on your own machine.
func TestLocalModeStaysHTTP(t *testing.T) {
	cfg, err := config.Load(config.Flags{StateDir: t.TempDir()})
	if err != nil || cfg.TLS != nil || cfg.URL("/") != "http://127.0.0.1:7080/" {
		t.Fatalf("TLS %v URL %q (err %v), want plain HTTP", cfg.TLS, cfg.URL("/"), err)
	}
}
