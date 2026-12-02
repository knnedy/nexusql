package mysql

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// splitViews moves the views out of tables, which information_schema.columns lists together.
// A view's enum column becomes text with its values, as no table declares that enum.
func (p *provider) splitViews(ctx context.Context, schema string, tables []db.Table, enums []db.EnumType) ([]db.Table, []db.View, []db.EnumType, error) {
	rows, err := p.conn.QueryContext(ctx, `SELECT TABLE_NAME, VIEW_DEFINITION FROM information_schema.views WHERE TABLE_SCHEMA = ?`, schema)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()
	defs := map[string]string{}
	for rows.Next() {
		var name, def string
		if err := rows.Scan(&name, &def); err != nil {
			return nil, nil, nil, fmt.Errorf("scan view: %w", err)
		}
		// MySQL names every table with its database; without it the view moves with the schema.
		defs[name] = strings.ReplaceAll(def, "`"+strings.ReplaceAll(schema, "`", "``")+"`.", "")
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}
	var kept []db.Table
	var views []db.View
	viewEnums := map[string]bool{}
	for _, t := range tables {
		def, ok := defs[t.Name]
		if !ok {
			kept = append(kept, t)
			continue
		}
		for i, f := range t.Fields {
			if e := slices.IndexFunc(enums, func(e db.EnumType) bool { return e.Name == string(f.Type) }); e >= 0 {
				viewEnums[string(f.Type)] = true
				t.Fields[i].Type, t.Fields[i].Allowed = db.FieldTypeText, enums[e].Values
			}
		}
		views = append(views, db.View{Name: t.Name, Schema: t.Schema, Fields: t.Fields, Definition: def})
	}
	enums = slices.DeleteFunc(enums, func(e db.EnumType) bool { return viewEnums[e.Name] })
	return kept, views, enums, nil
}
