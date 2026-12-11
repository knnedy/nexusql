package studio

import (
	"context"
	"io"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/dump"
)

// DumpQuery is which rows a dump holds: Tables limits it, Schema puts the SQL DDL first, and
// Limit > 0 stops each table after that many rows.
type DumpQuery struct {
	Tables []string
	Schema bool
	Limit  int
}

// Dump checks q against the shown schema and returns what writes the dump, so a refusal comes
// before any of it is written.
func (s *Service) Dump(ctx context.Context, q DumpQuery) (func(io.Writer) error, error) {
	conn, err := s.conn()
	if err != nil {
		return nil, err
	}
	schema, err := s.schemas.get(ctx, conn, true)
	if err != nil {
		return nil, err
	}
	if schema, err = schema.Subset(q.Tables); err != nil {
		return nil, invalid(err)
	}
	exp, err := db.ExporterFor(conn.Kind)
	if err != nil {
		return nil, invalid(err)
	}
	return func(w io.Writer) error {
		return dump.Write(ctx, w, conn.Impl, schema, exp, dump.Options{Schema: q.Schema, Limit: q.Limit})
	}, nil
}
