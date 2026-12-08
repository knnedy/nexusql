package studio

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// ConnectResult describes a freshly opened connection.
type ConnectResult struct {
	Provider  db.ProviderKind
	ProjectID string // empty when no matching project could be created or found
}

// Connect replaces any active connection and records it as a project.
func (s *Service) Connect(ctx context.Context, uri, name string) (ConnectResult, error) {
	return s.connect(ctx, uri, name, false)
}

// ConnectNew creates a new, empty database at uri (SQLite only), then connects as Connect does.
func (s *Service) ConnectNew(ctx context.Context, uri, name string) (ConnectResult, error) {
	return s.connect(ctx, uri, name, true)
}

func (s *Service) connect(ctx context.Context, uri, name string, create bool) (ConnectResult, error) {
	if uri == "" {
		return ConnectResult{}, invalid(errors.New("uri is required"))
	}

	if s.session.IsConnected() {
		s.session.Clear()
	}

	conn, err := s.dial(ctx, uri, create)
	if err != nil {
		return ConnectResult{}, err
	}

	if err := s.session.Set(conn); err != nil {
		conn.Close()
		return ConnectResult{}, err
	}

	if name == "" {
		name = fmt.Sprintf("Project %s", conn.Kind)
	}

	res := ConnectResult{Provider: conn.Kind}
	p, err := s.projects.Create(name, uri, conn.Kind)
	if err != nil {
		// name taken: reuse the project that already has this URI, if any
		for _, existing := range s.projects.List() {
			if existing.URI == uri {
				res.ProjectID = existing.ID
				break
			}
		}
		return res, nil
	}

	res.ProjectID = p.ID
	return res, nil
}

// dial opens uri within the connect timeout; a failure says why, without the password.
func (s *Service) dial(ctx context.Context, uri string, create bool) (*db.Connection, error) {
	cctx, cancel := context.WithTimeout(ctx, s.cfg.ConnectTimeout)
	defer cancel()
	opts := s.cfg.Files
	opts.CreateFile = create
	conn, err := db.Connect(cctx, uri, opts)
	if err == nil {
		return conn, nil
	}
	if errors.Is(cctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("no answer within %s: %w", s.cfg.ConnectTimeout, err)
	}
	var reason db.ConnectReason
	var nearby []string
	var ce *db.ConnectError
	if errors.As(err, &ce) {
		reason, nearby = ce.Reason, ce.Nearby
	}
	if errors.Is(cctx.Err(), context.DeadlineExceeded) {
		reason = db.ReasonTimeout
	}
	return nil, invalid(&db.ConnectError{Reason: reason, Err: scrubPassword(err, uri), Nearby: nearby})
}

// Disconnect closes the active connection.
func (s *Service) Disconnect() error {
	if !s.session.IsConnected() {
		return ErrNoConnection
	}
	s.session.Clear()
	return nil
}

func (s *Service) conn() (*db.Connection, error) {
	return s.session.Get()
}

// scrubPassword removes the URI's password from err's text, whatever produced it.
func scrubPassword(err error, uri string) error {
	u, perr := url.Parse(uri)
	if perr != nil || u.User == nil {
		return err
	}
	pw, ok := u.User.Password()
	if !ok || pw == "" || !strings.Contains(err.Error(), pw) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), pw, "****"))
}
