package main

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/config"
	"github.com/knnedy/nexusql/internal/lifecycle"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/server"
	"github.com/knnedy/nexusql/internal/session"
)

func quit(port string) (int, string) {
	var out bytes.Buffer
	code := runQuit(context.Background(), &out, []string{"-port", port})
	return code, out.String()
}

func TestQuitStopsTheRunningServer(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	l.Close()
	cfg, err := config.Load(config.Flags{Port: port, StateDir: stateDir()})
	if err != nil {
		t.Fatal(err)
	}
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	app := lifecycle.New(lifecycle.Options{Version: "dev"})
	srv := server.New(server.Options{Addr: cfg.Addr(), Token: cfg.Token, Session: session.NewStore(), Projects: proj, App: app})
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() { <-app.Done(); stop() }()
	ended := make(chan error, 1)
	go func() { ended <- server.Run(ctx, srv) }()

	if code, out := quit(port); code != 0 || !strings.Contains(out, "stopped") {
		t.Fatalf("code %d: %s", code, out)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the server still runs")
	}
}

// A stranger on the port is asked to prove itself and never told the token.
func TestQuitLeavesAStrangerAlone(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var posts int
	s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
			posts++
		}
	}))
	defer s.Close()
	_, port, _ := net.SplitHostPort(s.Listener.Addr().String())
	if code, out := quit(port); code != 0 || !strings.Contains(out, "not running") || posts != 0 {
		t.Fatalf("code %d, %d requests: %s", code, posts, out)
	}
	if exists(filepath.Join(home, ".nexusql")) {
		t.Error("quit made ~/.nexusql, which an uninstall had deleted")
	}
}
