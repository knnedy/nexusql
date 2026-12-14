// Package server assembles the HTTP handler tree and runs it until shutdown.
package server

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/knnedy/nexusql/internal/api"
	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/session"
	"github.com/knnedy/nexusql/internal/studio"
	"github.com/knnedy/nexusql/internal/ui"
)

const shutdownTimeout = 10 * time.Second

// Options holds everything the server needs from main.
type Options struct {
	Addr     string
	IsDev    bool
	Version  string
	App      api.App     // updates and quits NexusQL from its page; nil when it may not
	Token    string      // required on every request; "" only in development
	Expose   bool        // reachable from other machines: no Host check, and the token lasts one run
	TLS      *tls.Config // serve HTTPS only; nil serves plain HTTP
	Session  *session.Store
	Projects projects.Store
	// QueryTimeout bounds each database statement; 0 uses studio's default.
	QueryTimeout time.Duration
	Files        db.Options // which database files connections may open
	SampleDir    string     // where the sample bookshop is built; "" turns it off
}

// Server is the HTTP server plus the database session it closes on exit.
type Server struct {
	*http.Server
	session *session.Store
	studio  *studio.Service
	ln      net.Listener
}

// Listen takes the port, so nothing is announced or opened before it is ours; Run serves on it.
func (s *Server) Listen() (err error) {
	s.ln, err = net.Listen("tcp", s.Addr)
	return err
}

// OpenFile connects to the SQLite file at path before serving and returns its project's ID.
func (s *Server) OpenFile(ctx context.Context, path string) (string, error) {
	res, err := s.studio.OpenFile(ctx, path)
	return res.ProjectID, err
}

// New builds the server: the JSON API under /api, the embedded UI everywhere else.
func New(o Options) *Server {
	r := chi.NewRouter()
	r.Use(guard(o))
	svc := studio.New(o.Session, o.Projects, studio.Config{QueryTimeout: o.QueryTimeout, Files: o.Files, SampleDir: o.SampleDir})
	r.Mount("/api", api.Router(svc, api.Config{IsDev: o.IsDev, Version: o.Version, App: o.App}))
	r.Handle("/*", ui.Handler())

	queryTimeout := o.QueryTimeout
	if queryTimeout <= 0 {
		queryTimeout = studio.DefaultQueryTimeout
	}
	srv := &http.Server{
		Addr:        o.Addr,
		Handler:     r,
		ReadTimeout: 15 * time.Second,
		// Room for a statement to hit its own timeout and still report it.
		WriteTimeout: queryTimeout + 15*time.Second,
		IdleTimeout:  60 * time.Second,
		TLSConfig:    o.TLS,
	}
	return &Server{Server: srv, session: o.Session, studio: svc}
}

// Run serves until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, srv *Server) error {
	if srv.ln == nil {
		if err := srv.Listen(); err != nil {
			return err
		}
	}
	errc := make(chan error, 1)
	go func() {
		if srv.TLSConfig != nil {
			errc <- srv.ServeTLS(srv.ln, "", "") // the certificate is in TLSConfig
			return
		}
		errc <- srv.Serve(srv.ln)
	}()

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := srv.Shutdown(shutdownCtx) // waits for in-flight requests
	srv.session.Clear()              // then closes the database pool
	return err
}
