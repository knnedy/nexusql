package dbtest

import (
	"context"
	"maps"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

// Triggers creates tables counted (id, n, note) and count_log (id, what), then triggers on
// counted: inserting a row logs Logged rows to count_log, updating one sets its note to 'touched'.
type Triggers struct {
	Tables []string
	Setup  []string // the triggers, and on Postgres the functions they run
	Want   map[string]string
	Logged int
	// Function: each trigger keeps the CREATE FUNCTION it runs, which must exist first (Postgres).
	Function bool
	// View creates counted_view (id, n) over counted, and an INSTEAD OF INSERT trigger on it that
	// inserts into counted; nil where views take no triggers (MySQL).
	View []string
}

// testTriggers checks triggers are read with their timing and events, and that what is read
// recreates them, working, in an empty database.
func testTriggers(t *testing.T, h Harness) {
	if h.Triggers.Setup == nil {
		t.Skip("harness has no trigger fixture")
	}
	p := h.Open(t)
	for _, stmt := range append(h.Triggers.Tables, h.Triggers.Setup...) {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if log, _ := sch.Table("count_log"); len(log.Triggers) != 0 {
		t.Errorf("count_log triggers = %+v, want none", log.Triggers)
	}
	counted, _ := sch.Table("counted")
	got := map[string]string{}
	for _, tr := range counted.Triggers {
		got[tr.Name] = tr.Timing + " " + strings.Join(tr.Events, " OR ")
		if !strings.Contains(strings.ToUpper(tr.SQL), "CREATE TRIGGER") || (tr.Function != "") != h.Triggers.Function {
			t.Errorf("%s: SQL %q, function %q", tr.Name, tr.SQL, tr.Function)
		}
	}
	if !maps.Equal(got, h.Triggers.Want) {
		t.Fatalf("triggers = %v, want %v", got, h.Triggers.Want)
	}

	fresh := h.Open(t)
	for _, stmt := range h.Triggers.Tables {
		mustExec(t, fresh, stmt)
	}
	for _, tr := range counted.Triggers {
		if tr.Function != "" {
			mustExec(t, fresh, tr.Function)
		}
		mustExec(t, fresh, tr.SQL)
	}
	mustExec(t, fresh, `INSERT INTO counted (id, n) VALUES (1, 1)`)
	mustExec(t, fresh, `UPDATE counted SET n = 2 WHERE id = 1`)
	res, err := Script(context.Background(), fresh, `SELECT COUNT(*) AS c FROM count_log`, 0)
	if err != nil || len(res.Rows) != 1 || str(res.Records()[0]["c"]) != str(h.Triggers.Logged) {
		t.Errorf("count_log rows = %v (err %v), want %d: the recreated insert trigger did not run", res.Rows, err, h.Triggers.Logged)
	}
	res, err = Script(context.Background(), fresh, `SELECT note FROM counted WHERE id = 1`, 0)
	if err != nil || len(res.Rows) != 1 || str(res.Records()[0]["note"]) != "touched" {
		t.Errorf("note = %v (err %v), want touched: the recreated update trigger did not run", res.Rows, err)
	}
}

// testViewTriggers checks a view's INSTEAD OF trigger is read with the view, not lost, and that
// what is read recreates it, working, in an empty database.
func testViewTriggers(t *testing.T, h Harness) {
	if h.Triggers.View == nil {
		t.Skip("harness has no view trigger fixture")
	}
	p := h.Open(t)
	for _, stmt := range append(h.Triggers.Tables, h.Triggers.View...) {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	var view *db.View
	for i := range sch.Views {
		if sch.Views[i].Name == "counted_view" {
			view = &sch.Views[i]
		}
	}
	if view == nil || len(view.Triggers) != 1 {
		t.Fatalf("counted_view = %+v, want one trigger", view)
	}
	tr := view.Triggers[0]
	if tr.Timing != "INSTEAD OF" || strings.Join(tr.Events, " ") != "INSERT" || (tr.Function != "") != h.Triggers.Function {
		t.Errorf("trigger = %+v, want INSTEAD OF INSERT", tr)
	}

	fresh := h.Open(t)
	for _, stmt := range h.Triggers.Tables {
		mustExec(t, fresh, stmt)
	}
	mustExec(t, fresh, "CREATE VIEW counted_view AS "+view.Definition)
	if tr.Function != "" {
		mustExec(t, fresh, tr.Function)
	}
	mustExec(t, fresh, tr.SQL)
	mustExec(t, fresh, `INSERT INTO counted_view (id, n) VALUES (7, 3)`)
	res, err := Script(context.Background(), fresh, `SELECT n FROM counted WHERE id = 7`, 0)
	if err != nil || len(res.Rows) != 1 || str(res.Records()[0]["n"]) != "3" {
		t.Errorf("counted row = %v (err %v), want n 3: the recreated view trigger did not run", res.Rows, err)
	}
}
