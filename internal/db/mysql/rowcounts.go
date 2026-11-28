package mysql

import (
	"context"
	"database/sql"

	"github.com/knnedy/nexusql/internal/db"
)

// Above this, InnoDB's estimate stands in for a scan.
const exactCountLimit = 10_000

func (p *provider) RowCounts(ctx context.Context, tables []db.Table) (map[string]db.RowCount, error) {
	estimates := p.rowEstimates(ctx)
	return db.CountTables(ctx, tables, exactCountLimit, estimates, func(ctx context.Context, t db.Table, limit int64) (n int64, err error) {
		err = p.conn.QueryRowContext(ctx, db.CappedCountSQL(p.QuoteTable(t), limit)).Scan(&n)
		return n, err
	}), nil
}

// rowEstimates reads the current database's table statistics; without them every table is counted.
func (p *provider) rowEstimates(ctx context.Context) map[string]int64 {
	rows, err := p.conn.QueryContext(ctx,
		"SELECT TABLE_NAME, TABLE_ROWS FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()")
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var name string
		var n sql.NullInt64
		if rows.Scan(&name, &n) == nil && n.Valid {
			out[name] = n.Int64
		}
	}
	return out
}
