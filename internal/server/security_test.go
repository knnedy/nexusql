package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/server"
	"github.com/knnedy/nexusql/internal/session"
)

const token = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func handler(t *testing.T, opts server.Options) http.Handler {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	opts.Session, opts.Projects = session.NewStore(), proj
	if opts.Addr == "" {
		opts.Addr = "127.0.0.1:7080"
	}
	return server.New(opts).Handler
}

func do(h http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Host = "127.0.0.1:7080"
	for k, v := range headers {
		if k == "Host" {
			r.Host = v
			continue
		}
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestHostAllowlist(t *testing.T) {
	h := handler(t, server.Options{})
	for host, want := range map[string]int{
		"127.0.0.1:7080":   http.StatusOK,
		"localhost:7080":   http.StatusOK,
		"[::1]:7080":       http.StatusOK,
		"evil.com:7080":    http.StatusForbidden, // DNS rebinding
		"192.168.1.5:7080": http.StatusForbidden,
	} {
		if got := do(h, "GET", "/api/health", map[string]string{"Host": host}).Code; got != want {
			t.Errorf("Host %s: status %d, want %d", host, got, want)
		}
	}
}

func TestOriginCheckOnStateChangingRequests(t *testing.T) {
	cases := []struct {
		name   string
		dev    bool
		origin string
		block  bool
	}{
		{"same origin", false, "http://127.0.0.1:7080", false},
		{"no Origin header (curl)", false, "", false},
		{"foreign site", false, "https://evil.com", true},
		{"dev server outside dev mode", false, "http://localhost:3000", true},
		{"dev server in dev mode", true, "http://localhost:3000", false},
		{"null origin", false, "null", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := handler(t, server.Options{IsDev: c.dev})
			headers := map[string]string{}
			if c.origin != "" {
				headers["Origin"] = c.origin
			}
			got := do(h, "POST", "/api/disconnect", headers).Code
			if blocked := got == http.StatusForbidden; blocked != c.block {
				t.Fatalf("status %d, want blocked=%v", got, c.block)
			}
		})
	}
}

func TestTokenRequiredWhenExposed(t *testing.T) {
	h := handler(t, server.Options{Token: token, Expose: true, Addr: "0.0.0.0:7080"})
	lan := map[string]string{"Host": "192.168.1.5:7080"}

	t.Run("rejects requests without a token", func(t *testing.T) {
		if got := do(h, "GET", "/api/health", lan).Code; got != http.StatusUnauthorized {
			t.Fatalf("status %d, want 401", got)
		}
		if got := do(h, "GET", "/", lan).Code; got != http.StatusUnauthorized {
			t.Fatalf("UI status %d, want 401", got)
		}
	})

	t.Run("rejects a wrong token", func(t *testing.T) {
		hdr := map[string]string{"Host": lan["Host"], "Authorization": "Bearer " + strings.Repeat("0", 64)}
		if got := do(h, "GET", "/api/health", hdr).Code; got != http.StatusUnauthorized {
			t.Fatalf("status %d, want 401", got)
		}
	})

	t.Run("accepts a bearer token or the cookie", func(t *testing.T) {
		for _, hdr := range []map[string]string{
			{"Host": lan["Host"], "Authorization": "Bearer " + token},
			{"Host": lan["Host"], "Cookie": "nexusql_token=" + token},
		} {
			if got := do(h, "GET", "/api/health", hdr).Code; got != http.StatusOK {
				t.Fatalf("headers %v: status %d, want 200", hdr, got)
			}
		}
	})

	t.Run("token link sets an HttpOnly cookie and drops the token from the URL", func(t *testing.T) {
		w := do(h, "GET", "/studio/?token="+token+"&x=1", lan)
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/studio/?x=1" {
			t.Fatalf("status %d location %q, want 303 to /studio/?x=1", w.Code, w.Header().Get("Location"))
		}
		c := w.Result().Cookies()
		if len(c) != 1 || c[0].Name != "nexusql_token" || c[0].Value != token || !c[0].HttpOnly ||
			c[0].SameSite != http.SameSiteStrictMode {
			t.Fatalf("cookies %+v, want HttpOnly SameSite=Strict nexusql_token", c)
		}
	})
}

// No other site may frame NexusQL (clickjacking: without a token, a framed studio runs what a
// tricked click asks), sniff a response's type, or learn its URLs from links followed out.
func TestEveryResponseForbidsFramingAndLeaks(t *testing.T) {
	want := map[string]string{
		"X-Frame-Options":         "DENY",
		"Content-Security-Policy": "frame-ancestors 'none'",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
	}
	for _, c := range []struct {
		opts    server.Options
		target  string
		headers map[string]string
	}{
		{server.Options{}, "/", nil},
		{server.Options{}, "/api/health", nil},
		{server.Options{}, "/api/health", map[string]string{"Host": "evil.com"}}, // refused, still covered
		{server.Options{Token: token}, "/api/health", nil},                       // refused: no token
		{server.Options{Token: token}, "/?token=" + token, nil},                  // the swap for a cookie
	} {
		w := do(handler(t, c.opts), "GET", c.target, c.headers)
		for k, v := range want {
			if got := w.Header().Get(k); got != v {
				t.Errorf("%s (status %d): %s = %q, want %q", c.target, w.Code, k, got, v)
			}
		}
	}
}

// Locally the token comes with the Host check, as without one: a rebound name is refused first.
func TestLocalTokenKeepsTheHostCheck(t *testing.T) {
	h := handler(t, server.Options{Token: token})
	bearer := map[string]string{"Authorization": "Bearer " + token}
	if got := do(h, "GET", "/api/health", bearer).Code; got != http.StatusOK {
		t.Fatalf("loopback with token: status %d, want 200", got)
	}
	bearer["Host"] = "evil.com:7080"
	if got := do(h, "GET", "/api/health", bearer).Code; got != http.StatusForbidden {
		t.Fatalf("rebound host with token: status %d, want 403", got)
	}
	if got := do(h, "GET", "/api/health", nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("loopback without token: status %d, want 401", got)
	}
}

// The local token's cookie outlives the browser session, so bookmarks keep working; an exposed
// server's ends with it.
func TestTokenCookieLifetime(t *testing.T) {
	for _, c := range []struct {
		opts   server.Options
		maxAge int
	}{
		{server.Options{Token: token}, 400 * 24 * 60 * 60},
		{server.Options{Token: token, Expose: true}, 0},
	} {
		headers := map[string]string{}
		if c.opts.Expose {
			headers["Host"] = "192.168.1.5:7080"
		}
		w := do(handler(t, c.opts), "GET", "/?token="+token, headers)
		cookies := w.Result().Cookies()
		if len(cookies) != 1 || cookies[0].MaxAge != c.maxAge || !cookies[0].HttpOnly {
			t.Errorf("expose %v: cookies %+v, want one HttpOnly with MaxAge %d", c.opts.Expose, cookies, c.maxAge)
		}
	}
}

// A browser without the token gets a page saying where the link is; the API keeps a short error.
func TestMissingTokenPage(t *testing.T) {
	page := map[string]string{"Accept": "text/html,application/xhtml+xml"}
	for _, c := range []struct {
		name, target string
		opts         server.Options
		headers      map[string]string
		html         bool
		says         []string
		never        []string
	}{
		{"local page", "/studio/", server.Options{Token: token}, page, true,
			[]string{"browser it opens", "~/.nexusql/token"}, []string{"printed"}},
		{"exposed page", "/", server.Options{Token: token, Expose: true}, page, true,
			[]string{"printed", "new link each time"}, []string{"~/.nexusql/token"}},
		{"wrong token", "/?token=nope", server.Options{Token: token}, page, true,
			[]string{"does not match"}, nil},
		{"api", "/api/health", server.Options{Token: token}, page, false, nil, nil},
		{"no Accept", "/", server.Options{Token: token}, nil, false, nil, nil},
	} {
		w := do(handler(t, c.opts), "GET", c.target, c.headers)
		isHTML := strings.HasPrefix(w.Header().Get("Content-Type"), "text/html")
		if w.Code != http.StatusUnauthorized || isHTML != c.html {
			t.Errorf("%s: status %d type %q, want 401 html=%v", c.name, w.Code, w.Header().Get("Content-Type"), c.html)
			continue
		}
		for _, s := range c.says {
			if !strings.Contains(w.Body.String(), s) {
				t.Errorf("%s: page lacks %q", c.name, s)
			}
		}
		for _, s := range c.never {
			if strings.Contains(w.Body.String(), s) {
				t.Errorf("%s: page says %q", c.name, s)
			}
		}
		if strings.Contains(w.Body.String(), token) {
			t.Errorf("%s: page shows the token", c.name)
		}
	}
}
