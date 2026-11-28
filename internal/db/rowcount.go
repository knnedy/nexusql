package db

import (
	"context"
	"fmt"
)

// CountKind says how far a row count can be trusted.
type CountKind string

const (
	CountExact    CountKind = "exact"
	CountEstimate CountKind = "estimate" // from the database's own statistics
	CountAtLeast  CountKind = "atLeast"  // counting stopped here
)

// RowCount is one table's size.
type RowCount struct {
	Rows int64     `json:"rows"`
	Kind CountKind `json:"kind"`
}

// CappedCountSQL counts a quoted table's rows, reading no more than limit of them.
func CappedCountSQL(quotedTable string, limit int64) string {
	return fmt.Sprintf("SELECT COUNT(*) FROM (SELECT 1 FROM %s LIMIT %d) AS capped", quotedTable, limit)
}

// CountTables trusts estimates of limit rows or more and counts the rest up to limit.
// A table that cannot be counted is left out; out of time, it returns what it has.
func CountTables(ctx context.Context, tables []Table, limit int64, estimates map[string]int64,
	count func(ctx context.Context, t Table, limit int64) (int64, error)) map[string]RowCount {
	out := make(map[string]RowCount, len(tables))
	for _, t := range tables {
		if est := estimates[t.Name]; est >= limit {
			out[t.Name] = RowCount{Rows: est, Kind: CountEstimate}
			continue
		}
		n, err := count(ctx, t, limit+1) // one past tells "exactly limit" from "more"
		if ctx.Err() != nil {
			break
		}
		switch {
		case err != nil:
		case n > limit:
			out[t.Name] = RowCount{Rows: limit, Kind: CountAtLeast}
		default:
			out[t.Name] = RowCount{Rows: n, Kind: CountExact}
		}
	}
	return out
}
