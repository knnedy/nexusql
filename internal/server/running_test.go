package server_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/server"
	"github.com/knnedy/nexusql/internal/session"
)

// serve runs a server on a free port and returns its address.
func serve(t *testing.T, o server.Options) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	o.Addr = free.Addr().String()
	free.Close()
	o.Session, o.Projects = session.NewStore(), proj
	srv := server.New(o)
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx, srv) }()
	t.Cleanup(func() { cancel(); <-done })
	return o.Addr
}

func TestRunningKnowsItsOwnServer(t *testing.T) {
	addr := serve(t, server.Options{Token: token})
	if !server.Running(context.Background(), addr, token) {
		t.Error("did not recognise the server holding the same token")
	}
	if server.Running(context.Background(), addr, strings.Repeat("a", 64)) {
		t.Error("took another account's server for this one")
	}
	if err := server.New(server.Options{Addr: addr, Session: session.NewStore()}).Listen(); err == nil {
		t.Error("a second server took the same port")
	}
}

// Whatever else holds the port must neither pass for NexusQL nor learn the token.
func TestRunningTellsAStrangerNothing(t *testing.T) {
	real := serve(t, server.Options{Token: token})
	var seen strings.Builder
	stranger := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.Write(&seen)
		res, err := http.Get("http://" + real + r.URL.RequestURI()) // relays the question
		if err != nil {
			return
		}
		defer res.Body.Close()
		_ = res.Write(w)
	}))
	defer stranger.Close()
	if server.Running(context.Background(), strings.TrimPrefix(stranger.URL, "http://"), token) {
		t.Error("a stranger relaying to the real server passed for it")
	}
	if seen.Len() == 0 || strings.Contains(seen.String(), token) {
		t.Errorf("the stranger saw %q", seen.String())
	}
}

func TestRunningIsLocalOnly(t *testing.T) {
	path := "/running?nonce=" + strings.Repeat("0", 32)
	if w := do(handler(t, server.Options{Token: token}), "GET", path, nil); w.Code != http.StatusOK || len(w.Body.String()) != 64 {
		t.Errorf("local: %d %q", w.Code, w.Body)
	}
	if w := do(handler(t, server.Options{Token: token}), "GET", path, map[string]string{"Host": "evil.example"}); w.Code != http.StatusForbidden {
		t.Errorf("another host name: %d", w.Code)
	}
	if w := do(handler(t, server.Options{Token: token, Expose: true}), "GET", path, nil); w.Code != http.StatusUnauthorized {
		t.Errorf("exposed: %d, want the token asked for", w.Code)
	}
}
