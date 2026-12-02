package mysql

import (
	"context"
	"fmt"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// splitViews moves the views out of tables, which information_schema.columns lists together.
func (p *provider) splitViews(ctx context.Context, schema string, tables []db.Table) ([]db.Table, []db.View, error) {
	rows, err := p.conn.QueryContext(ctx, `SELECT TABLE_NAME, VIEW_DEFINITION FROM information_schema.views WHERE TABLE_SCHEMA = ?`, schema)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	defs := map[string]string{}
	for rows.Next() {
		var name, def string
		if err := rows.Scan(&name, &def); err != nil {
			return nil, nil, fmt.Errorf("scan view: %w", err)
		}
		// MySQL names every table with its database; without it the view moves with the schema.
		defs[name] = strings.ReplaceAll(def, "`"+strings.ReplaceAll(schema, "`", "``")+"`.", "")
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var kept []db.Table
	var views []db.View
	for _, t := range tables {
		if def, ok := defs[t.Name]; ok {
			views = append(views, db.View{Name: t.Name, Schema: t.Schema, Fields: t.Fields, Definition: def})
		} else {
			kept = append(kept, t)
		}
	}
	return kept, views, nil
}
