package studio

import (
	"context"

	"github.com/knnedy/nexusql/internal/rowdiff"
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
