package db

import (
	"fmt"
	"strings"
)

// Where holds one dialect's pieces of a rows WHERE clause.
type Where struct {
	Quote      func(name string) string
	Param      func(n int) string             // the nth placeholder, counting from 1
	ILike      func(col, param string) string // case-insensitive LIKE, backslash escape
	Arg        func(f Field, v string) any    // a filter value as the column's type
	Searchable func(f Field) bool
}

var comparisons = map[FilterOp]string{
	FilterEq: "=", FilterNe: "<>", FilterLt: "<", FilterLte: "<=", FilterGt: ">", FilterGte: ">=",
}

// Clause renders req's search and filters as " WHERE ..." (or "") with its
// args. Every value is a parameter; names come from the introspected table.
func (w Where) Clause(req RowsRequest) (string, []any, error) {
	var conds []string
	var args []any
	param := func(v any) string {
		args = append(args, v)
		return w.Param(len(args))
	}

	if req.Search != "" {
		var anyOf []string
		pattern := LikeContains(req.Search)
		for _, f := range req.Table.Fields {
			if w.Searchable(f) {
				anyOf = append(anyOf, w.ILike(w.Quote(f.Name), param(pattern)))
			}
		}
		if len(anyOf) > 0 {
			conds = append(conds, "("+strings.Join(anyOf, " OR ")+")")
		}
	}

	for _, f := range req.Filters {
		col := w.Quote(f.Field.Name)
		want := 1
		switch f.Op {
		case FilterIsNull, FilterNotNull:
			want = 0
		case FilterIn:
			want = max(1, len(f.Values))
		}
		if len(f.Values) != want {
			return "", nil, fmt.Errorf("filter %s on %s takes %d values, got %d", f.Op, f.Field.Name, want, len(f.Values))
		}

		switch f.Op {
		case FilterIsNull:
			conds = append(conds, col+" IS NULL")
		case FilterNotNull:
			conds = append(conds, col+" IS NOT NULL")
		case FilterContains:
			conds = append(conds, w.ILike(col, param(LikeContains(f.Values[0]))))
		case FilterStartsWith:
			conds = append(conds, w.ILike(col, param(LikePrefix(f.Values[0]))))
		case FilterIn:
			ps := make([]string, len(f.Values))
			for i, v := range f.Values {
				ps[i] = param(w.Arg(f.Field, v))
			}
			conds = append(conds, col+" IN ("+strings.Join(ps, ", ")+")")
		default:
			op, ok := comparisons[f.Op]
			if !ok {
				return "", nil, fmt.Errorf("unknown filter %q", f.Op)
			}
			conds = append(conds, col+" "+op+" "+param(w.Arg(f.Field, f.Values[0])))
		}
	}

	if len(req.After) > 0 {
		cond, err := w.after(req, param)
		if err != nil {
			return "", nil, err
		}
		conds = append(conds, cond)
	}

	if len(conds) == 0 {
		return "", nil, nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args, nil
}

// OrderFields is the full page order: the sort column, then every primary-key
// column not already in it, so ties never reorder between pages.
func (r RowsRequest) OrderFields() []Field {
	var out []Field
	if r.Sort != nil {
		out = append(out, *r.Sort)
	}
	for _, f := range r.Table.Fields {
		if f.IsPrimaryKey && (r.Sort == nil || f.Name != r.Sort.Name) {
			out = append(out, f)
		}
	}
	return out
}

// Cursor is row's order values as text, for keyset paging; false when one has no plain text form.
func Cursor(fields []Field, row map[string]any) ([]string, bool) {
	out := make([]string, len(fields))
	for i, f := range fields {
		switch v := row[f.Name].(type) {
		case string:
			if f.Type == FieldTypeBytea {
				return nil, false
			}
			out[i] = v
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, bool:
			out[i] = fmt.Sprint(v)
		default:
			return nil, false
		}
	}
	return out, true
}

// Order renders req's ORDER BY; every column takes the sort direction.
func (w Where) Order(req RowsRequest) string {
	fields := req.OrderFields()
	if len(fields) == 0 {
		return ""
	}
	dir := " ASC"
	if req.SortDir == SortDesc {
		dir = " DESC"
	}
	cols := make([]string, len(fields))
	for i, f := range fields {
		cols[i] = w.Quote(f.Name) + dir
	}
	return " ORDER BY " + strings.Join(cols, ", ")
}

// after renders the keyset condition for req.After, expanded so no dialect
// needs row values: a > ? OR (a = ? AND b > ?) ..., with < when descending.
func (w Where) after(req RowsRequest, param func(any) string) (string, error) {
	fields := req.OrderFields()
	if len(fields) != len(req.After) {
		return "", fmt.Errorf("cursor has %d values for %d order columns", len(req.After), len(fields))
	}
	op := " > "
	if req.SortDir == SortDesc {
		op = " < "
	}
	anyOf := make([]string, len(fields))
	for i, f := range fields {
		var all []string
		for j := range i {
			all = append(all, w.Quote(fields[j].Name)+" = "+param(w.Arg(fields[j], req.After[j])))
		}
		all = append(all, w.Quote(f.Name)+op+param(w.Arg(f, req.After[i])))
		anyOf[i] = "(" + strings.Join(all, " AND ") + ")"
	}
	return "(" + strings.Join(anyOf, " OR ") + ")", nil
}
