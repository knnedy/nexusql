package studio

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/migrate"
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
	p, err := s.projects.Get(id)
	if err != nil {
		return thereSide{}, classifyProjectErr(err)
	}
	conn, err := s.dial(ctx, p.URI, false)
	if err != nil {
		return thereSide{}, err
	}
	defer conn.Close()

	list, err := conn.Impl.Schemas(ctx)
	if err != nil {
		return thereSide{}, err
	}
	switch {
	case schema == "":
		schema = openingSchema(list, conn.Impl.DefaultSchema())
	case !slices.ContainsFunc(list, func(sn db.SchemaName) bool { return sn.Name == schema }):
		return thereSide{}, invalid(fmt.Errorf("%s has no schema %q", p.Name, schema))
	}
	sch, err := introspect(ctx, conn, schema)
	if err != nil {
		return thereSide{}, err
	}
	return thereSide{ComparedProject{ID: p.ID, Name: p.Name, Provider: conn.Kind}, schema, list, sch}, nil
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

func (s *Service) match(ctx context.Context, th thereSide, run bool, expect string) (Matching, error) {
	conn, err := s.conn()
	if err != nil {
		return Matching{}, err
	}
	here, err := s.Schema(ctx, "")
	if err != nil {
		return Matching{}, err
	}
	if th.project.Provider != conn.Kind {
		return Matching{}, invalid(fmt.Errorf("%s is a %s database and this one %s: SQL to match needs both the same kind", th.project.Name, th.project.Provider, conn.Kind))
	}
	exp, err := db.ExporterFor(conn.Kind)
	if err != nil {
		return Matching{}, invalid(err)
	}
	d := conn.Impl.Editing()
	sc := migrate.Match(here, th.schema, conn.Impl, d, exp)
	stmts := sc.Statements
	atomic := d.TransactionalDDL && len(stmts) > 1
	if atomic {
		stmts = slices.Concat([]string{"BEGIN;"}, stmts, []string{"COMMIT;"})
	}
	stmts = slices.Concat(sc.Before, stmts, sc.After) // outside the transaction: they set up the session
	m := Matching{SQL: strings.Join(stmts, "\n"), Statements: len(sc.Statements), Skipped: sc.Skipped, Deletes: sc.Deletes}
	switch {
	case !run:
		return m, nil
	case m.SQL == "":
		return Matching{}, invalid(fmt.Errorf("nothing to change"))
	case m.SQL != expect:
		return Matching{}, classed{ErrConflict, fmt.Errorf("a schema changed since this SQL was written; review it again")}
	}
	return m, s.runChanges(ctx, conn, m.SQL, true, len(stmts), atomic)
}
