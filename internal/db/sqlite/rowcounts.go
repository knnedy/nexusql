package sqlite

import (
	"context"

	"github.com/knnedy/nexusql/internal/db"
)

// SQLite keeps no row statistics, and counting this many takes milliseconds.
const exactCountLimit = 100_000

func (p *provider) RowCounts(ctx context.Context, tables []db.Table) (map[string]db.RowCount, error) {
	return db.CountTables(ctx, tables, exactCountLimit, nil, func(ctx context.Context, t db.Table, limit int64) (n int64, err error) {
		err = p.conn.QueryRowContext(ctx, db.CappedCountSQL(p.QuoteTable(t), limit)).Scan(&n)
		return n, err
	}), nil
}
