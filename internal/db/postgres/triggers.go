package postgres

import (
	"context"

	"github.com/knnedy/nexusql/internal/db"
)

// Triggers the user wrote: not the ones enforcing constraints (tgisinternal), nor a partition's
// copies of its parent's. A built-in function cannot be recreated, so it has no definition.
const queryTriggers = `
SELECT c.relname, t.tgname, t.tgtype, pg_get_triggerdef(t.oid, true),
       CASE WHEN f.pronamespace = 'pg_catalog'::regnamespace THEN '' ELSE pg_get_functiondef(t.tgfoid) END
FROM pg_trigger t
JOIN pg_class c ON c.oid = t.tgrelid
JOIN pg_namespace n ON n.oid = c.relnamespace
JOIN pg_proc f ON f.oid = t.tgfoid
WHERE n.nspname = $1 AND c.relkind IN ('r', 'p') AND NOT t.tgisinternal AND t.tgparentid = 0
ORDER BY c.relname, t.tgname
`

// tgtype bits, from PostgreSQL's catalog/pg_trigger.h.
const (
	tgBefore   = 1 << 1
	tgInsert   = 1 << 2
	tgDelete   = 1 << 3
	tgUpdate   = 1 << 4
	tgTruncate = 1 << 5
	tgInstead  = 1 << 6
)

func (p *provider) introspectTriggers(ctx context.Context, schema string, tables []db.Table) error {
	rows, err := p.pool.Query(ctx, queryTriggers, schema)
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := map[string]*db.Table{}
	for i := range tables {
		byName[tables[i].Name] = &tables[i]
	}
	for rows.Next() {
		var table string
		var tg db.Trigger
		var typ int16
		if err := rows.Scan(&table, &tg.Name, &typ, &tg.SQL, &tg.Function); err != nil {
			return err
		}
		tg.Timing, tg.Events = triggerType(typ)
		if t := byName[table]; t != nil {
			t.Triggers = append(t.Triggers, tg)
		}
	}
	return rows.Err()
}

// triggerType decodes tgtype into a timing and its events, in INSERT, UPDATE, DELETE order.
func triggerType(typ int16) (timing string, events []string) {
	switch {
	case typ&tgInstead != 0:
		timing = "INSTEAD OF"
	case typ&tgBefore != 0:
		timing = "BEFORE"
	default:
		timing = "AFTER"
	}
	for _, e := range []struct {
		bit  int16
		name string
	}{{tgInsert, "INSERT"}, {tgUpdate, "UPDATE"}, {tgDelete, "DELETE"}, {tgTruncate, "TRUNCATE"}} {
		if typ&e.bit != 0 {
			events = append(events, e.name)
		}
	}
	return timing, events
}
