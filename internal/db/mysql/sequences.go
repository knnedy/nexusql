package mysql

import (
	"context"
	"fmt"
	"slices"

	"github.com/knnedy/nexusql/internal/db"
)

// splitSequences takes MariaDB's sequences out of tables (information_schema lists them as
// tables) and reads their settings. A default drawing from one loses its database name, so the
// schema recreates anywhere. MySQL has no sequences: this finds none.
func (p *provider) splitSequences(ctx context.Context, schema string, tables []db.Table) ([]db.Table, []db.Sequence, error) {
	rows, err := p.conn.QueryContext(ctx, `SELECT TABLE_NAME FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'SEQUENCE' ORDER BY TABLE_NAME`, schema)
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, nil, err
		}
		names = append(names, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if len(names) == 0 {
		return tables, nil, nil
	}

	seqs := make([]db.Sequence, 0, len(names))
	for _, name := range names { // names come from information_schema, quoted
		s := db.Sequence{Name: name}
		var cycle int
		err := p.conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT start_value, increment, minimum_value,
			maximum_value, cache_size, cycle_option FROM %s.%s`, quoteIdent(schema), quoteIdent(name))).
			Scan(&s.Start, &s.Increment, &s.Min, &s.Max, &s.Cache, &cycle)
		if err != nil {
			return nil, nil, fmt.Errorf("sequence %s: %w", name, err)
		}
		s.Cycle = cycle != 0
		seqs = append(seqs, s)
	}

	tables = slices.DeleteFunc(tables, func(t db.Table) bool { return slices.Contains(names, t.Name) })
	for i := range tables {
		for j := range tables[i].Fields {
			f := &tables[i].Fields[j]
			if f.DefaultValue == nil {
				continue
			}
			for _, name := range names {
				if *f.DefaultValue == "(nextval("+quoteIdent(schema)+"."+quoteIdent(name)+"))" {
					d := "(nextval(" + quoteIdent(name) + "))"
					f.DefaultValue, f.Sequence = &d, name
				}
			}
		}
	}
	return tables, seqs, nil
}
