package postgres

import (
	"context"
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/knnedy/nexusql/internal/db"
)

// where is this dialect's WHERE builder for rows of t.
func (p *provider) where(t db.Table) db.Where {
	return db.Where{
		Quote:      p.QuoteIdentifier,
		Param:      func(n int) string { return fmt.Sprintf("$%d", n) },
		ILike:      func(col, param string) string { return col + "::text ILIKE " + param },
		Arg:        func(_ db.Field, v string) any { return v },
		Searchable: searchable,
	}
}

func (p *provider) FetchRows(ctx context.Context, req db.RowsRequest) ([]string, []map[string]any, error) {
	w := p.where(req.Table)
	clause, args, err := w.Clause(req)
	if err != nil {
		return nil, nil, err
	}
	offset := req.Offset
	if len(req.After) > 0 {
		offset = 0
	}
	query := "SELECT * FROM " + p.QuoteTable(req.Table) + clause + w.Order(req) +
		" LIMIT " + w.Param(len(args)+1) + " OFFSET " + w.Param(len(args)+2)
	rows, err := p.pool.Query(ctx, query, append(args, req.Limit, offset)...)
	if err != nil {
		return nil, nil, fmt.Errorf("query rows: %w", err)
	}
	return collect(rows)
}

func (p *provider) CountRows(ctx context.Context, req db.RowsRequest) (int64, error) {
	req.After = nil // the count covers every page
	clause, args, err := p.where(req.Table).Clause(req)
	if err != nil {
		return 0, err
	}
	var total int64
	if err := p.pool.QueryRow(ctx, "SELECT COUNT(*) FROM "+p.QuoteTable(req.Table)+clause, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count rows: %w", err)
	}
	return total, nil
}

// searchable reports whether search matches against f (text-like columns).
func searchable(f db.Field) bool {
	switch f.Type {
	case db.FieldTypeText, db.FieldTypeVarchar, db.FieldTypeChar, db.FieldTypeUUID, "name", "citext":
		return true
	}
	return false
}

func (p *provider) UpdateRow(ctx context.Context, t db.Table, key []db.KeyValue, target db.Field, value *string) error {
	where := make([]string, len(key))
	args := []any{value} // pgx sends a nil *string as NULL
	for i, k := range key {
		args = append(args, k.Value)
		where[i] = fmt.Sprintf("%s = $%d", p.QuoteIdentifier(k.Field.Name), len(args))
	}
	query := fmt.Sprintf("UPDATE %s SET %s = $1 WHERE %s",
		p.QuoteTable(t), p.QuoteIdentifier(target.Name), strings.Join(where, " AND "))

	tag, err := p.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update row: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return db.ErrRowNotFound
	}
	return nil
}

// typeNames names built-in types by OID; types it does not know (enums, domains) read "".
var typeNames = pgtype.NewMap()

// collect reads every row into column names and value maps, then closes rows.
func collect(rows pgx.Rows) ([]string, []map[string]any, error) {
	res, err := collectCapped(rows, 0, nil)
	return res.Columns, res.Records(), err
}

// collectCapped reads at most maxRows rows (0: all), noting whether more existed.
func collectCapped(rows pgx.Rows, maxRows int, stop context.CancelFunc) (db.QueryResult, error) {
	defer rows.Close()
	fields := rows.FieldDescriptions()
	columns := make([]string, len(fields))
	for i, f := range fields {
		columns[i] = string(f.Name)
	}

	result := make([][]any, 0)
	truncated := false
	for rows.Next() {
		if maxRows > 0 && len(result) == maxRows {
			truncated = true
			if stop != nil {
				stop() // abandon the rest instead of reading it
			}
			break
		}
		values, err := rows.Values()
		if err != nil {
			return db.QueryResult{}, fmt.Errorf("scan row: %w", err)
		}
		row := make([]any, len(columns))
		for i := range columns {
			row[i] = normalizeValue(values[i], fields[i].DataTypeOID)
		}
		result = append(result, row)
	}
	rows.Close()
	if err := rows.Err(); err != nil && !truncated {
		return db.QueryResult{}, err
	}
	types := make([]string, len(fields))
	for i, f := range fields {
		if t, ok := typeNames.TypeForOID(f.DataTypeOID); ok {
			types[i] = t.Name
		}
	}
	return db.QueryResult{Columns: columns, ColumnTypes: types, Rows: result, Truncated: truncated}, nil
}

func normalizeValue(v any, oid uint32) any {
	switch x := v.(type) {
	case [16]byte:
		return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", x[0:4], x[4:6], x[6:8], x[8:10], x[10:16])
	case time.Time:
		switch oid {
		case pgtype.DateOID:
			return db.Date(x)
		case pgtype.TimestampOID:
			return db.LocalTime(x)
		}
		return db.Instant(x)
	case pgtype.Numeric:
		return numericText(x) // exact digits, never a float
	case driver.Valuer: // other pgtype values (time, interval, ...) in their text form
		if dv, err := x.Value(); err == nil {
			return db.WireValue(dv)
		}
	}
	return db.WireValue(v)
}

func numericText(n pgtype.Numeric) any {
	v, err := n.Value()
	if err != nil || v == nil {
		return nil
	}
	return v
}

func (p *provider) InsertRow(ctx context.Context, t db.Table, values []db.ColumnValue) (map[string]any, error) {
	key, err := p.insertRow(ctx, t, values)
	if err != nil {
		return nil, err
	}
	chosen := make([]db.Field, len(values))
	for i, v := range values {
		chosen[i] = v.Field
	}
	if err := catchUp(ctx, p.pool, p.QuoteTable(t), chosen); err != nil {
		return nil, fmt.Errorf("insert row: %w", err)
	}
	return key, nil
}

func (p *provider) insertRow(ctx context.Context, t db.Table, values []db.ColumnValue) (map[string]any, error) {
	query := "INSERT INTO " + p.QuoteTable(t) + " DEFAULT VALUES"
	args := make([]any, len(values))
	if len(values) > 0 {
		cols := make([]string, len(values))
		params := make([]string, len(values))
		for i, v := range values {
			cols[i] = p.QuoteIdentifier(v.Field.Name)
			params[i] = fmt.Sprintf("$%d", i+1)
			args[i] = v.Value // pgx sends a nil *string as NULL
		}
		query = fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", p.QuoteTable(t), strings.Join(cols, ", "), strings.Join(params, ", "))
	}
	var pk []string
	for _, f := range t.Fields {
		if f.IsPrimaryKey {
			pk = append(pk, p.QuoteIdentifier(f.Name))
		}
	}
	if len(pk) == 0 {
		if _, err := p.pool.Exec(ctx, query, args...); err != nil {
			return nil, fmt.Errorf("insert row: %w", err)
		}
		return map[string]any{}, nil
	}
	rows, err := p.pool.Query(ctx, query+" RETURNING "+strings.Join(pk, ", "), args...)
	if err != nil {
		return nil, fmt.Errorf("insert row: %w", err)
	}
	_, got, err := collect(rows)
	if err != nil {
		return nil, fmt.Errorf("insert row: %w", err)
	}
	if len(got) != 1 {
		return nil, fmt.Errorf("insert row: read back %d keys, want 1", len(got))
	}
	return got[0], nil
}

func (p *provider) DeleteRows(ctx context.Context, t db.Table, keys [][]db.KeyValue) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("delete rows: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // a no-op after Commit
	for _, key := range keys {
		where := make([]string, len(key))
		args := make([]any, len(key))
		for i, k := range key {
			where[i] = fmt.Sprintf("%s = $%d", p.QuoteIdentifier(k.Field.Name), i+1)
			args[i] = k.Value
		}
		tag, err := tx.Exec(ctx, "DELETE FROM "+p.QuoteTable(t)+" WHERE "+strings.Join(where, " AND "), args...)
		if err != nil {
			return fmt.Errorf("delete rows: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return db.ErrRowNotFound
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("delete rows: %w", err)
	}
	return nil
}
