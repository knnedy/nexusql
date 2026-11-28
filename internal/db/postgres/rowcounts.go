package postgres

import (
	"context"

	"github.com/knnedy/nexusql/internal/db"
)

// Above this, the planner's estimate stands in for a scan.
const exactCountLimit = 10_000

func (p *provider) RowCounts(ctx context.Context, tables []db.Table) (map[string]db.RowCount, error) {
	estimates := p.rowEstimates(ctx, tables)
	return db.CountTables(ctx, tables, exactCountLimit, estimates, func(ctx context.Context, t db.Table, limit int64) (n int64, err error) {
		err = p.pool.QueryRow(ctx, db.CappedCountSQL(p.QuoteTable(t), limit)).Scan(&n)
		return n, err
	}), nil
}

// rowEstimates reads pg_class; a table never analysed reports -1 and gets counted.
func (p *provider) rowEstimates(ctx context.Context, tables []db.Table) map[string]int64 {
	if len(tables) == 0 {
		return nil
	}
	rows, err := p.pool.Query(ctx,
		`SELECT c.relname, c.reltuples::bigint FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		 WHERE n.nspname = $1 AND c.relkind IN ('r', 'p')`, tables[0].Schema)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var name string
		var n int64
		if rows.Scan(&name, &n) == nil {
			out[name] = n
		}
	}
	return out
}
