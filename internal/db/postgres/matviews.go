package postgres

import (
	"context"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// information_schema leaves materialized views out, so their columns come from pg_attribute.
const queryMaterialized = `
SELECT c.relname, a.attname, t.typname, NOT a.attnotnull, format_type(a.atttypid, a.atttypmod),
    pg_get_viewdef(c.oid, true), COALESCE(col_description(c.oid, a.attnum), ''), c.relispopulated
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
JOIN pg_type t ON t.oid = a.atttypid
WHERE c.relkind = 'm' AND n.nspname = $1
ORDER BY c.relname, a.attnum
`

// introspectMaterialized reads schema's materialized views, columns and definition.
func (p *provider) introspectMaterialized(ctx context.Context, schema string) ([]db.View, error) {
	rows, err := p.pool.Query(ctx, queryMaterialized, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var views []db.View
	for rows.Next() {
		var name, col, typ, native, def, comment string
		var nullable, populated bool
		if err := rows.Scan(&name, &col, &typ, &nullable, &native, &def, &comment, &populated); err != nil {
			return nil, err
		}
		if len(views) == 0 || views[len(views)-1].Name != name {
			def = strings.TrimSuffix(strings.TrimSpace(def), ";")
			views = append(views, db.View{Name: name, Schema: schema, Definition: def, Materialized: true, Unpopulated: !populated})
		}
		v := &views[len(views)-1]
		v.Fields = append(v.Fields, db.Field{Name: col, Type: normalizeType(typ), Nullable: nullable, NativeType: native, Comment: comment})
	}
	return views, rows.Err()
}
