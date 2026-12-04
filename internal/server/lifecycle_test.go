package server_test

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/config"
	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	_ "github.com/knnedy/nexusql/internal/db/sqlite"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/server"
	"github.com/knnedy/nexusql/internal/session"
)

func TestShutdownClosesTheDatabase(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.Connect(context.Background(), dbtest.SQLiteFile(t, "a.db"), db.Options{})
	if err != nil {
		t.Fatal(err)
	}
	sess := session.NewStore()
	if err := sess.Set(conn); err != nil {
		t.Fatal(err)
	}

	srv := server.New(server.Options{Addr: "127.0.0.1:0", Session: sess, Projects: proj})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx, srv) }()
	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
	if sess.IsConnected() {
		t.Fatal("database connection still open after shutdown")
	}
}

func TestWriteTimeoutOutlastsQueries(t *testing.T) {
	srv := server.New(server.Options{Addr: "127.0.0.1:0", Session: session.NewStore(), QueryTimeout: time.Minute})
	if srv.WriteTimeout <= time.Minute {
		t.Fatalf("WriteTimeout %s, want longer than the 1m query timeout", srv.WriteTimeout)
	}
}

// With TLS set the server speaks only HTTPS, and the token cookie is marked Secure.
func TestServesHTTPSWhenTLSIsSet(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(config.Flags{Host: "127.0.0.1", Port: "0", Expose: true, StateDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	srv := server.New(server.Options{Addr: addr, Token: cfg.Token, Expose: true, TLS: cfg.TLS,
		Session: session.NewStore(), Projects: proj})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx, srv) }()
	t.Cleanup(func() { cancel(); <-done })

	client := &http.Client{
		Transport:     &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, // self-signed
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var res *http.Response
	for range 50 {
		if res, err = client.Get("https://" + addr + "/?token=" + cfg.Token); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if c := res.Cookies(); res.StatusCode != http.StatusSeeOther || len(c) != 1 || !c[0].Secure {
		t.Fatalf("status %d cookies %+v, want 303 and one Secure cookie", res.StatusCode, c)
	}
	if res, err := http.Get("http://" + addr + "/api/health"); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("plain HTTP: status %d, want it refused", res.StatusCode)
		}
	}
}
