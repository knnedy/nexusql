package postgres

import (
	"cmp"
	"context"
	"slices"

	"github.com/knnedy/nexusql/internal/db"
)

// Unique indexes cover unique constraints too. Each key part comes with its text, its column
// (none for an expression) and its sort order; INCLUDE columns are left out.
const queryIndexes = `
SELECT t.relname, ic.relname, i.indisunique, i.indisprimary,
  array_agg(coalesce(a.attname::text, '') ORDER BY k.ord),
  array_agg(pg_get_indexdef(i.indexrelid, k.ord::int, true) ORDER BY k.ord),
  array_agg((i.indoption[k.ord - 1] & 1) = 1 ORDER BY k.ord),
  coalesce(pg_get_expr(i.indpred, i.indrelid, true), ''),
  EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid = i.indexrelid AND c.contype = 'u')
FROM pg_index i
JOIN pg_class t ON t.oid = i.indrelid
JOIN pg_class ic ON ic.oid = i.indexrelid
JOIN pg_namespace n ON n.oid = t.relnamespace
CROSS JOIN LATERAL unnest(i.indkey::int2[]) WITH ORDINALITY AS k(attnum, ord)
LEFT JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = k.attnum AND k.attnum > 0
WHERE n.nspname = $1 AND k.ord <= i.indnkeyatts
GROUP BY t.relname, ic.relname, i.indisunique, i.indisprimary, i.indexrelid, i.indpred, i.indrelid
ORDER BY t.relname, i.indexrelid
`

// introspectIndexes fills each table's primary key, plain unique column sets and other indexes,
// and each materialized view's indexes, unique ones included.
func (p *provider) introspectIndexes(ctx context.Context, schema string, tables []db.Table, views []db.View) error {
	rows, err := p.pool.Query(ctx, queryIndexes, schema)
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := map[string]*db.Table{}
	for i := range tables {
		byName[tables[i].Name] = &tables[i]
	}
	viewNamed := map[string]*db.View{}
	for i := range views {
		viewNamed[views[i].Name] = &views[i]
	}
	for rows.Next() {
		var table, index, where string
		var unique, primary, constraint bool
		var cols, defs []string
		var descs []bool
		if err := rows.Scan(&table, &index, &unique, &primary, &cols, &defs, &descs, &where, &constraint); err != nil {
			return err
		}
		ix := db.Index{Name: index, Columns: []string{}, Where: where}
		for k, col := range cols {
			part := db.IndexPart{Column: col, Desc: descs[k]}
			if col == "" {
				part.Expr = defs[k]
			} else {
				ix.Columns = append(ix.Columns, col)
			}
			ix.Parts = append(ix.Parts, part)
		}
		if v := viewNamed[table]; v != nil { // a view has no key or unique sets of its own
			ix.Unique = unique
			v.Indexes = append(v.Indexes, ix)
			continue
		}
		t := byName[table]
		if t == nil {
			continue
		}
		if primary {
			t.PrimaryKey, t.PrimaryKeyName = ix.Columns, index
			continue
		}
		if unique && where == "" && len(ix.Columns) == len(ix.Parts) {
			t.Unique = append(t.Unique, ix.Columns)
			t.UniqueKeys = append(t.UniqueKeys, db.UniqueKey{Name: index, Columns: ix.Columns, Constraint: constraint})
			continue
		}
		ix.Unique = unique
		t.Indexes = append(t.Indexes, ix)
	}
	for _, t := range byName {
		slices.SortFunc(t.Indexes, func(a, b db.Index) int { return cmp.Compare(a.Name, b.Name) })
	}
	for _, v := range viewNamed {
		slices.SortFunc(v.Indexes, func(a, b db.Index) int { return cmp.Compare(a.Name, b.Name) })
	}
	return rows.Err()
}
