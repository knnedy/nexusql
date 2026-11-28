package studio

import (
	"context"

	"github.com/knnedy/nexusql/internal/db"
)

// RowCounts sizes every table of the active connection, as far as time allows.
func (s *Service) RowCounts(ctx context.Context) (map[string]db.RowCount, error) {
	conn, err := s.conn()
	if err != nil {
		return nil, err
	}
	schema, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return nil, err
	}
	qctx, cancel := s.bounded(ctx)
	defer cancel()
	return conn.Impl.RowCounts(qctx, schema.Tables)
}
