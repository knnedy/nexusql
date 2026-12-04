package mysql

import (
	"context"

	"github.com/knnedy/nexusql/internal/db"
)

// ACTION_ORDER keeps several triggers on one timing and event in the order they run.
const queryTriggers = `
SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, ACTION_TIMING, EVENT_MANIPULATION, ACTION_STATEMENT
FROM information_schema.TRIGGERS
WHERE TRIGGER_SCHEMA = ?
ORDER BY EVENT_OBJECT_TABLE, ACTION_TIMING, EVENT_MANIPULATION, ACTION_ORDER
`

// introspectTriggers gives each table its triggers. The CREATE TRIGGER is rebuilt from its parts,
// without the DEFINER that SHOW CREATE TRIGGER adds: that user need not exist elsewhere.
func (p *provider) introspectTriggers(ctx context.Context, schema string, tables []db.Table) error {
	rows, err := p.conn.QueryContext(ctx, queryTriggers, schema)
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := map[string]*db.Table{}
	for i := range tables {
		byName[tables[i].Name] = &tables[i]
	}
	for rows.Next() {
		var table, name, timing, event, body string
		if err := rows.Scan(&table, &name, &timing, &event, &body); err != nil {
			return err
		}
		if t := byName[table]; t != nil {
			t.Triggers = append(t.Triggers, db.Trigger{
				Name: name, Timing: timing, Events: []string{event},
				SQL: "CREATE TRIGGER " + quoteIdent(name) + " " + timing + " " + event + " ON " +
					quoteIdent(table) + " FOR EACH ROW " + body,
			})
		}
	}
	return rows.Err()
}
