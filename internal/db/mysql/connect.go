package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/knnedy/nexusql/internal/db"
)

type provider struct {
	conn     *sql.DB
	maria    bool   // MariaDB, whose catalog shows defaults as SQL
	database string // the one the URI names; others are reached by qualified names
}

func init() {
	db.Register(db.ProviderKindMySQL, func(ctx context.Context, uri string, opts db.Options) (db.Provider, error) {
		if opts.CreateFile {
			return nil, db.ErrCannotCreate
		}
		return Connect(ctx, uri) // no local files to confine
	})
	db.RegisterExporter(db.ProviderKindMySQL, exporter{})
}

// Connect opens a pooled connection to a MySQL database and returns a
// db.Provider implementation backed by it. uri is expected in the form
// mysql://user:pass@host:port/dbname?tls=true; it becomes a driver config
// (see config in dsn.go).
func Connect(ctx context.Context, uri string) (db.Provider, error) {
	cfg, err := config(uri)
	if err != nil {
		return nil, fmt.Errorf("invalid connection URI: %w", err)
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to open connection pool: %w", err)
	}
	conn := sql.OpenDB(connector)

	// Mirrors the pool values used by the Postgres provider's pgxpool config.
	conn.SetMaxOpenConns(5)
	conn.SetMaxIdleConns(1)
	conn.SetConnMaxLifetime(30 * time.Minute)
	conn.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := conn.PingContext(pingCtx); err != nil {
		conn.Close()
		return nil, &db.ConnectError{Reason: connectReason(err), Err: fmt.Errorf("database unreachable: %w", err)}
	}

	var version string
	_ = conn.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version) // "11.4.2-MariaDB-…"
	return &provider{conn: conn, maria: strings.Contains(strings.ToLower(version), "mariadb"), database: cfg.DBName}, nil
}

func (p *provider) Kind() db.ProviderKind {
	return db.ProviderKindMySQL
}

func (p *provider) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
}

// connectReason reads MySQL's refusal numbers, then the shared network failures.
func connectReason(err error) db.ConnectReason {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1045: // ER_ACCESS_DENIED_ERROR
			return db.ReasonAuth
		case 1049: // ER_BAD_DB_ERROR
			return db.ReasonNoDatabase
		}
	}
	return db.NetReason(err)
}
