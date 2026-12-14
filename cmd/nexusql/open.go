package main

import (
	"errors"
	"fmt"
	"github.com/knnedy/nexusql/internal/config"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/knnedy/nexusql/internal/db"
)

// isFileArg reports whether a word after nexusql names a SQLite file rather than a command.
func isFileArg(arg string) bool {
	if arg == "" {
		return false
	}
	if strings.ContainsAny(arg, `/\`) {
		return true
	}
	switch strings.ToLower(filepath.Ext(arg)) {
	case ".db", ".sqlite", ".sqlite3", ".db3":
		return true
	}
	info, err := os.Stat(arg)
	return err == nil && !info.IsDir()
}

// studioLink is the address to open, with the access token and the project to open, if any.
func studioLink(base, token, open string) string {
	var q []string
	if token != "" {
		q = append(q, "token="+url.QueryEscape(token))
	}
	if open != "" {
		q = append(q, "open="+url.QueryEscape(open))
	}
	link := base
	if len(q) > 0 {
		link += "?" + strings.Join(q, "&")
	}
	return link
}

// openBrowser opens link once addr accepts connections; it gives up quietly.
func openBrowser(addr, link string) {
	for range 50 {
		if c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", link)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", link)
	default:
		cmd = exec.Command("xdg-open", link)
	}
	_ = cmd.Start()
}

// openError words a failure to open the file given on the command line; a missing file
// names the databases beside it, as the connect page does.
func openError(file string, err error) string {
	var ce *db.ConnectError
	if !errors.As(err, &ce) || ce.Reason != db.ReasonNoFile {
		return err.Error()
	}
	abs, aerr := filepath.Abs(file)
	if aerr != nil {
		abs = file
	}
	msg := "no SQLite database at " + abs
	if len(ce.Nearby) > 0 {
		msg += "\n  beside it: " + strings.Join(ce.Nearby, ", ")
	}
	return msg
}

// portError words a failure to listen, with the way out: another port.
func portError(cfg config.Config, err error) string {
	return fmt.Sprintf("can't use %s; another program may hold it (%v)\n  try another port: nexusql -port 7081", cfg.Addr(), err)
}

// devURL is Next's dev server, which `make dev` starts beside the API.
const devURL = "http://localhost:3000/"

// startupLinks returns the address to print and the one to open in the browser ("" opens none).
// Locally the opened browser receives the token, so the printed address can stay plain.
func startupLinks(cfg config.Config, open string, browser bool) (shown, opened string) {
	base := cfg.URL("/")
	if cfg.IsDev { // the pages being edited are Next's, which calls this API
		base = devURL
	}
	full := studioLink(base, cfg.Token, open)
	if !browser || open == "" && (cfg.Expose || cfg.IsDev) {
		return full, ""
	}
	if cfg.Expose || cfg.Token == "" {
		return full, full
	}
	return cfg.URL("/"), full
}
