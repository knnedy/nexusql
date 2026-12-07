package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/knnedy/nexusql/internal/db"
)

// where is this dialect's WHERE builder for rows of t.
func (p *provider) where(t db.Table) db.Where {
	return db.Where{
		Quote: quoteIdent,
		Param: func(int) string { return "?" },
		// SQLite has no ILIKE; LOWER() on both sides is the ASCII equivalent.
		ILike:      func(col, param string) string { return "LOWER(" + col + ") LIKE LOWER(" + param + `) ESCAPE '\'` },
		Arg:        func(f db.Field, v string) any { return editArg(f, &v) },
		Searchable: func(f db.Field) bool { return searchable(t, f) },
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
	rows, err := p.conn.QueryContext(ctx, query, append(args, req.Limit, offset)...)
	if err != nil {
		return nil, nil, fmt.Errorf("query rows: %w", err)
	}
	defer rows.Close()
	return scanRows(rows)
}

func (p *provider) CountRows(ctx context.Context, req db.RowsRequest) (int64, error) {
	req.After = nil // the count covers every page
	clause, args, err := p.where(req.Table).Clause(req)
	if err != nil {
		return 0, err
	}
	var total int64
	if err := p.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+p.QuoteTable(req.Table)+clause, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count rows: %w", err)
	}
	return total, nil
}

// searchable reports whether search matches against f (text-like columns).
func searchable(t db.Table, f db.Field) bool {
	switch f.Type {
	case db.FieldTypeText, db.FieldTypeVarchar, db.FieldTypeChar,
		db.FieldTypeUUID, db.FieldTypeJSON, db.FieldTypeJSONB:
		return true
	}
	return false
}

func (p *provider) UpdateRow(ctx context.Context, t db.Table, key []db.KeyValue, target db.Field, value *string) error {
	where := make([]string, len(key))
	args := []any{editArg(target, value)}
	for i, k := range key {
		where[i] = quoteIdent(k.Field.Name) + " = ?"
		args = append(args, k.Value)
	}
	query := fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s",
		p.QuoteTable(t), quoteIdent(target.Name), strings.Join(where, " AND "))

	result, err := p.conn.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update row: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return db.ErrRowNotFound
	}
	return nil
}

// editArg converts the text the grid shows back into the column's type; nil is NULL.
func editArg(f db.Field, v *string) any {
	if v == nil {
		return nil
	}
	s := *v
	switch f.Type {
	case db.FieldTypeBytea:
		if b, ok := db.ParseHex(s); ok {
			return b
		}
	case db.FieldTypeBoolean:
		switch strings.ToLower(s) {
		case "true", "1":
			return int64(1)
		case "false", "0":
			return int64(0)
		}
	}
	return s // INTEGER/REAL/NUMERIC affinity converts numeric text itself
}

// scanRows reads all rows from a *sql.Rows into a column list and a slice
// of generic maps, converting each value via normalizeValue.
func scanRows(rows *sql.Rows) ([]string, []map[string]any, error) {
	res, err := scanRowsCapped(rows, 0)
	return res.Columns, res.Records(), err
}

// scanRowsCapped reads at most maxRows rows (0: all), noting whether more existed.
func scanRowsCapped(rows *sql.Rows, maxRows int) (db.QueryResult, error) {
	columns, err := rows.Columns()
	if err != nil {
		return db.QueryResult{}, fmt.Errorf("get columns: %w", err)
	}

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return db.QueryResult{}, fmt.Errorf("get column types: %w", err)
	}
	declaredTypes := make([]string, len(colTypes))
	for i, ct := range colTypes {
		declaredTypes[i] = ct.DatabaseTypeName()
	}

	result := make([][]any, 0)
	truncated := false
	for rows.Next() {
		if maxRows > 0 && len(result) == maxRows {
			truncated = true
			break
		}
		values := make([]any, len(columns))
		scanArgs := make([]any, len(columns))
		for i := range values {
			scanArgs[i] = &values[i]
		}
		if err := rows.Scan(scanArgs...); err != nil {
			return db.QueryResult{}, fmt.Errorf("scan row: %w", err)
		}

		row := make([]any, len(columns))
		for i := range columns {
			row[i] = normalizeValue(values[i], declaredTypes[i])
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return db.QueryResult{}, err
	}
	types := make([]string, len(declaredTypes))
	for i, t := range declaredTypes {
		types[i] = strings.ToLower(t)
	}
	return db.QueryResult{Columns: columns, ColumnTypes: types, Rows: result, Truncated: truncated}, nil
}

// normalizeValue makes a scanned value JSON-safe. SQLite types values, not
// columns, so the declared type decides how bytes, times and 0/1 read.
func normalizeValue(v any, declaredType string) any {
	typ := normalizeType(declaredType)
	switch x := v.(type) {
	case []byte:
		switch typ {
		case db.FieldTypeBytea:
			return db.Hex(x)
		case db.FieldTypeJSON:
			return db.JSONValue(x)
		}
		return string(x)
	case string:
		if typ == db.FieldTypeJSON {
			return db.JSONValue([]byte(x))
		}
	case int64:
		if typ == db.FieldTypeBoolean && (x == 0 || x == 1) {
			return x == 1
		}
	case time.Time:
		// The driver parses DATE/DATETIME text; text without an offset comes back as UTC.
		switch {
		case typ == db.FieldTypeDate:
			return db.Date(x)
		case x.Location() == time.UTC:
			return db.LocalTime(x)
		}
		return db.Instant(x)
	}
	return db.WireValue(v)
}

func (p *provider) InsertRow(ctx context.Context, t db.Table, values []db.ColumnValue) (map[string]any, error) {
	query := "INSERT INTO " + p.QuoteTable(t) + " DEFAULT VALUES"
	args := make([]any, len(values))
	if len(values) > 0 {
		cols := make([]string, len(values))
		for i, v := range values {
			cols[i] = quoteIdent(v.Field.Name)
			args[i] = editArg(v.Field, v.Value)
		}
		query = fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", p.QuoteTable(t),
			strings.Join(cols, ", "), strings.TrimSuffix(strings.Repeat("?, ", len(values)), ", "))
	}
	var pk []string
	for _, f := range t.Fields {
		if f.IsPrimaryKey {
			pk = append(pk, quoteIdent(f.Name))
		}
	}
	if len(pk) == 0 {
		if _, err := p.conn.ExecContext(ctx, query, args...); err != nil {
			return nil, fmt.Errorf("insert row: %w", err)
		}
		return map[string]any{}, nil
	}
	rows, err := p.conn.QueryContext(ctx, query+" RETURNING "+strings.Join(pk, ", "), args...)
	if err != nil {
		return nil, fmt.Errorf("insert row: %w", err)
	}
	_, got, err := scanRows(rows)
	if err != nil {
		return nil, fmt.Errorf("insert row: %w", err)
	}
	if len(got) != 1 {
		return nil, fmt.Errorf("insert row: read back %d keys, want 1", len(got))
	}
	return got[0], nil
}

func (p *provider) DeleteRows(ctx context.Context, t db.Table, keys [][]db.KeyValue) error {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete rows: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	for _, key := range keys {
		where := make([]string, len(key))
		args := make([]any, len(key))
		for i, k := range key {
			where[i] = quoteIdent(k.Field.Name) + " = ?"
			args[i] = k.Value
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM "+p.QuoteTable(t)+" WHERE "+strings.Join(where, " AND "), args...)
		if err != nil {
			return fmt.Errorf("delete rows: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("delete rows: %w", err)
		} else if n == 0 {
			return db.ErrRowNotFound
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete rows: %w", err)
	}
	return nil
}
