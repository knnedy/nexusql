package sqlite

import (
	"context"
	"fmt"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

func (p *provider) introspectViews(ctx context.Context) ([]db.View, error) {
	rows, err := p.conn.QueryContext(ctx, `SELECT name, sql FROM sqlite_master WHERE type = 'view' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	type def struct{ name, sql string }
	var defs []def
	for rows.Next() {
		var d def
		if err := rows.Scan(&d.name, &d.sql); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan view: %w", err)
		}
		defs = append(defs, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	views := make([]db.View, 0, len(defs))
	for _, d := range defs {
		cols, err := p.tableInfo(ctx, d.name)
		if err != nil {
			return nil, fmt.Errorf("introspect columns for view %s: %w", d.name, err)
		}
		fields := make([]db.Field, 0, len(cols))
		for _, c := range cols {
			fields = append(fields, db.Field{Name: c.name, Type: normalizeType(c.declType), Nullable: true, NativeType: c.declType})
		}
		views = append(views, db.View{Name: d.name, Fields: fields, Definition: viewSelect(d.sql)})
	}
	return views, nil
}

// viewSelect is the query of a CREATE VIEW: the text after its first AS, as only the view's
// name and column names come before it.
func viewSelect(createSQL string) string {
	for _, t := range db.Tokenize(createSQL, sqlscan.SQLite) {
		if t.IsWord("AS") {
			return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(createSQL[t.End:]), ";"))
		}
	}
	return createSQL
}
