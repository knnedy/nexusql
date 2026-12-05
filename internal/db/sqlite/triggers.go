package sqlite

import (
	"context"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// introspectTriggers gives each table and view its triggers, by name, from the CREATE TRIGGER
// SQLite keeps.
func (p *provider) introspectTriggers(ctx context.Context, tables []db.Table, views []db.View) error {
	rows, err := p.conn.QueryContext(ctx, `SELECT name, tbl_name, sql FROM sqlite_master WHERE type = 'trigger' ORDER BY name`)
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := map[string]*[]db.Trigger{}
	for i := range tables {
		byName[strings.ToLower(tables[i].Name)] = &tables[i].Triggers
	}
	for i := range views {
		byName[strings.ToLower(views[i].Name)] = &views[i].Triggers
	}
	for rows.Next() {
		var name, table, sql string
		if err := rows.Scan(&name, &table, &sql); err != nil {
			return err
		}
		if ts := byName[strings.ToLower(table)]; ts != nil {
			timing, event := triggerShape(sql)
			*ts = append(*ts, db.Trigger{Name: name, Timing: timing, Events: []string{event}, SQL: sql})
		}
	}
	return rows.Err()
}

// triggerShape reads the timing and event of CREATE [TEMP] TRIGGER [IF NOT EXISTS] name
// [BEFORE | AFTER | INSTEAD OF] event; SQLite runs a trigger naming no timing BEFORE.
func triggerShape(sql string) (timing, event string) {
	toks := db.Tokenize(sql, sqlscan.SQLite)
	i := 0
	for i < len(toks) && !toks[i].IsWord("TRIGGER") {
		i++
	}
	i++
	if i+2 < len(toks) && toks[i].IsWord("IF") {
		i += 3 // IF NOT EXISTS
	}
	i++ // the name
	if i+1 < len(toks) && toks[i].Kind == '.' {
		i += 2 // schema.name
	}
	timing = "BEFORE"
	switch {
	case i < len(toks) && (toks[i].IsWord("BEFORE") || toks[i].IsWord("AFTER")):
		timing, i = strings.ToUpper(toks[i].Text), i+1
	case i < len(toks) && toks[i].IsWord("INSTEAD"):
		timing, i = "INSTEAD OF", i+2
	}
	if i < len(toks) {
		event = strings.ToUpper(toks[i].Text)
	}
	return timing, event
}
