package studio

import (
	"context"
	"fmt"
	"strings"

	"github.com/knnedy/nexusql/internal/rowdiff"
	"github.com/knnedy/nexusql/internal/seed"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// RowComparison is the open project's rows against another project's, table by table.
type RowComparison struct {
	There  ComparedProject `json:"there"`
	Schema string          `json:"schema"` // the schema read there
	Tables []rowdiff.Table `json:"tables"`
}

// CompareRowsWith pairs the rows of each table the open schema shares with project id's
// (its opening schema when schema is ""). Both sides are only read; no query timeout applies,
// since a big table takes a while, so the request's own context bounds it.
func (s *Service) CompareRowsWith(ctx context.Context, id, schema string) (RowComparison, error) {
	conn, err := s.conn()
	if err != nil {
		return RowComparison{}, err
	}
	here, err := s.Schema(ctx, "")
	if err != nil {
		return RowComparison{}, err
	}
	th, other, err := s.openThere(ctx, id, schema)
	if other != nil {
		defer other.Close()
	}
	if err != nil {
		return RowComparison{}, err
	}
	tables, err := rowdiff.Compare(ctx, rowdiff.Side{Rows: conn.Impl, Schema: here}, rowdiff.Side{Rows: other.Impl, Schema: th.schema},
		rowdiff.Options{Read: s.cfg.CompareRowsRead, Listed: s.cfg.CompareRowsListed})
	if err != nil {
		return RowComparison{}, err
	}
	return RowComparison{There: th.project, Schema: th.name, Tables: tables}, nil
}

// RowMatching is the SQL that gives the open project another's rows: what it deletes, and
// the tables it leaves alone.
type RowMatching struct {
	SQL        string            `json:"sql"`
	Statements int               `json:"statements"` // in SQL, BEGIN and COMMIT aside
	Deletes    []rowdiff.Deleted `json:"deletes"`
	Skipped    []string          `json:"skipped"`
}

// MatchRowsWith writes the SQL that makes the open project's rows match project id's; run runs
// it in one transaction if it is still expect, the SQL shown, so nothing runs unseen.
func (s *Service) MatchRowsWith(ctx context.Context, id, schema string, run bool, expect string) (RowMatching, error) {
	th, other, err := s.openThere(ctx, id, schema)
	if other != nil {
		defer other.Close()
	}
	if err != nil {
		return RowMatching{}, err
	}
	conn, here, err := s.matchable(ctx, th)
	if err != nil {
		return RowMatching{}, err
	}
	tables, err := rowdiff.Compare(ctx, rowdiff.Side{Rows: conn.Impl, Schema: here}, rowdiff.Side{Rows: other.Impl, Schema: th.schema},
		rowdiff.Options{Read: s.cfg.CompareRowsRead, Listed: s.cfg.CompareRowsListed})
	if err != nil {
		return RowMatching{}, err
	}
	order, err := seed.Order(here)
	if err != nil { // a cycle of keys: the schema's order, and the run says what it refused
		order = nil
		for _, t := range here.Tables {
			order = append(order, t.Name)
		}
	}
	sc, err := rowdiff.Match(tables, here, order, conn.Impl, conn.Impl.Editing())
	if err != nil {
		return RowMatching{}, err
	}
	m := RowMatching{Statements: len(sc.Statements), Deletes: sc.Deletes, Skipped: sc.Skipped}
	if m.Deletes == nil {
		m.Deletes = []rowdiff.Deleted{}
	}
	if m.Skipped == nil {
		m.Skipped = []string{}
	}
	switch len(sc.Statements) {
	case 0:
	case 1:
		m.SQL = sc.Statements[0]
	default:
		m.SQL = "BEGIN;\n" + strings.Join(sc.Statements, "\n") + "\nCOMMIT;"
	}
	switch {
	case !run:
		return m, nil
	case m.SQL == "":
		return RowMatching{}, invalid(fmt.Errorf("nothing to change"))
	case m.SQL != expect:
		return RowMatching{}, classed{ErrConflict, fmt.Errorf("the rows changed since this SQL was written; review it again")}
	}
	return m, s.runChanges(ctx, conn, m.SQL, true, len(sqlscan.Split(m.SQL, conn.Impl.Syntax())), m.Statements > 1)
}
