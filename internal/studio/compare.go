package studio

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/migrate"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Comparison is the open schema against one of another project's.
type Comparison struct {
	There   ComparedProject `json:"there"`
	Schema  string          `json:"schema"`  // the schema read there
	Schemas []db.SchemaName `json:"schemas"` // there's others to pick; nil: one per connection
	Diff    db.SchemaDiff   `json:"diff"`
}

// ComparedProject names the project compared with.
type ComparedProject struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Provider db.ProviderKind `json:"provider"`
}

// CompareWith reads project id's schema (its opening one when schema is "") on a connection of
// its own, which only introspects and closes after, and diffs the open schema against it.
func (s *Service) CompareWith(ctx context.Context, id, schema string) (Comparison, error) {
	th, err := s.readThere(ctx, id, schema)
	if err != nil {
		return Comparison{}, err
	}
	return s.compare(ctx, th)
}

func (s *Service) compare(ctx context.Context, th thereSide) (Comparison, error) {
	here, err := s.Schema(ctx, "")
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{There: th.project, Schema: th.name, Schemas: th.list, Diff: db.Compare(here, th.schema)}, nil
}

type thereSide struct {
	project ComparedProject
	name    string // the schema read
	list    []db.SchemaName
	schema  *db.Schema
}

// readThere reads project id's schema on a connection of its own, which only introspects.
func (s *Service) readThere(ctx context.Context, id, schema string) (thereSide, error) {
	th, conn, err := s.openThere(ctx, id, schema)
	if conn != nil {
		conn.Close()
	}
	return th, err
}

// openThere is readThere leaving the connection open for more reads; the caller closes it.
func (s *Service) openThere(ctx context.Context, id, schema string) (thereSide, *db.Connection, error) {
	p, err := s.projects.Get(id)
	if err != nil {
		return thereSide{}, nil, classifyProjectErr(err)
	}
	conn, err := s.dial(ctx, p.URI, false)
	if err != nil {
		return thereSide{}, nil, err
	}
	th, err := s.introspectThere(ctx, conn, p.ID, p.Name, schema)
	return th, conn, err
}

func (s *Service) introspectThere(ctx context.Context, conn *db.Connection, id, name, schema string) (thereSide, error) {
	list, err := conn.Impl.Schemas(ctx)
	if err != nil {
		return thereSide{}, err
	}
	switch {
	case schema == "":
		schema = openingSchema(list, conn.Impl)
	case !slices.ContainsFunc(list, func(sn db.SchemaName) bool { return sn.Name == schema }):
		return thereSide{}, invalid(fmt.Errorf("%s has no schema %q", name, schema))
	}
	sch, err := introspect(ctx, conn, schema)
	if err != nil {
		return thereSide{}, err
	}
	return thereSide{ComparedProject{ID: id, Name: name, Provider: conn.Kind}, schema, list, sch}, nil
}

// Matching is the SQL that makes the open schema match another project's: what it removes with
// its data, and what it can't do here.
type Matching struct {
	SQL        string   `json:"sql"`
	Statements int      `json:"statements"` // in SQL, BEGIN and COMMIT aside
	Skipped    []string `json:"skipped"`
	Deletes    []string `json:"deletes"`
}

// MatchWith writes the SQL that makes the open schema match project id's; run runs it, if it is
// still expect, the SQL shown, so nothing runs unseen when either schema changed since.
func (s *Service) MatchWith(ctx context.Context, id, schema string, run bool, expect string) (Matching, error) {
	th, err := s.readThere(ctx, id, schema)
	if err != nil {
		return Matching{}, err
	}
	return s.match(ctx, th, run, expect)
}

// Migration is the SQL to match as a migration: Up as MatchWith writes it, Down the same
// written the other way, so that running Up then Down leaves the schema as it was.
type Migration struct {
	Up   Matching `json:"up"`
	Down Matching `json:"down"`
}

// MigrationWith writes the SQL to match project id's schema, and the SQL that undoes it.
func (s *Service) MigrationWith(ctx context.Context, id, schema string) (Migration, error) {
	th, err := s.readThere(ctx, id, schema)
	if err != nil {
		return Migration{}, err
	}
	return s.migration(ctx, th)
}

func (s *Service) migration(ctx context.Context, th thereSide) (Migration, error) {
	conn, here, err := s.matchable(ctx, th)
	if err != nil {
		return Migration{}, err
	}
	up, _, err := script(conn, here, th.schema)
	if err != nil {
		return Migration{}, err
	}
	down, _, err := script(conn, th.schema, here)
	return Migration{Up: up, Down: down}, err
}

// matchable is the open connection and schema, when th is of the same kind of database.
func (s *Service) matchable(ctx context.Context, th thereSide) (*db.Connection, *db.Schema, error) {
	conn, err := s.conn()
	if err != nil {
		return nil, nil, err
	}
	here, err := s.Schema(ctx, "")
	if err != nil {
		return nil, nil, err
	}
	if th.project.Provider != conn.Kind {
		return nil, nil, invalid(fmt.Errorf("%s is a %s database and this one %s: SQL to match needs both the same kind", th.project.Name, th.project.Provider, conn.Kind))
	}
	return conn, here, nil
}

// script is the SQL that turns from into to on conn's kind of database; atomic when it runs
// in one transaction.
func script(conn *db.Connection, from, to *db.Schema) (m Matching, atomic bool, err error) {
	exp, err := db.ExporterFor(conn.Kind)
	if err != nil {
		return Matching{}, false, invalid(err)
	}
	d := conn.Impl.Editing()
	sc := migrate.Match(from, to, conn.Impl, d, exp)
	stmts := sc.Statements
	atomic = d.TransactionalDDL && len(stmts) > 1
	if atomic {
		stmts = slices.Concat([]string{"BEGIN;"}, stmts, []string{"COMMIT;"})
	}
	stmts = slices.Concat(sc.Before, stmts, sc.After) // outside the transaction: they set up the session
	return Matching{SQL: strings.Join(stmts, "\n"), Statements: len(sc.Statements), Skipped: sc.Skipped, Deletes: sc.Deletes}, atomic, nil
}

func (s *Service) match(ctx context.Context, th thereSide, run bool, expect string) (Matching, error) {
	conn, here, err := s.matchable(ctx, th)
	if err != nil {
		return Matching{}, err
	}
	m, atomic, err := script(conn, here, th.schema)
	if err != nil {
		return Matching{}, err
	}
	switch {
	case !run:
		return m, nil
	case m.SQL == "":
		return Matching{}, invalid(fmt.Errorf("nothing to change"))
	case m.SQL != expect:
		return Matching{}, classed{ErrConflict, fmt.Errorf("a schema changed since this SQL was written; review it again")}
	}
	return m, s.runChanges(ctx, conn, m.SQL, true, len(sqlscan.Split(m.SQL, conn.Impl.Syntax())), atomic)
}
