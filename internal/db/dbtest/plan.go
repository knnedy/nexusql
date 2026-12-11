package dbtest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Plans is what a dialect's plans carry: costs, and real rows when measured.
type Plans struct {
	Costs   bool
	Measure bool
}

// testPlans: a filter on an unindexed column reads the whole table, a key lookup does not, and
// measuring adds real rows without changing anything.
func testPlans(t *testing.T, h Harness) {
	ctx := context.Background()
	p := setup(t, h)
	explain := func(t *testing.T, sql string, measure bool) (db.Plan, error) {
		t.Helper()
		st := sqlscan.Split(sql, p.Syntax())
		if len(st) != 1 {
			t.Fatalf("%q split into %d", sql, len(st))
		}
		return p.Explain(ctx, st[0], db.ExplainOptions{Measure: measure})
	}

	t.Run("a filter on a plain column reads every row", func(t *testing.T) {
		plan, err := explain(t, `SELECT title FROM posts WHERE title = 'Hello'`, false)
		if err != nil {
			t.Fatal(err)
		}
		scan := find(plan.Steps, func(s db.PlanStep) bool { return s.FullScan })
		if scan == nil || (scan.Table != "posts" && scan.Alias != "posts") {
			t.Fatalf("no full scan of posts in %+v", plan.Steps)
		}
		if plan.Raw == "" || plan.Measured || plan.Costs != h.Plans.Costs {
			t.Errorf("raw %q measured %v costs %v, want costs %v", plan.Raw, plan.Measured, plan.Costs, h.Plans.Costs)
		}
		if h.Plans.Costs && (plan.Steps[0].Cost == nil || *plan.Steps[0].Cost <= 0) {
			t.Errorf("no cost on %+v", plan.Steps[0])
		}
		if !strings.Contains(scan.Filter+strings.Join(scan.Detail, " "), "Hello") && plan.Costs {
			t.Errorf("the filter is not on the scan: %+v", scan)
		}
	})
	t.Run("a key lookup does not", func(t *testing.T) {
		plan, err := explain(t, `SELECT email FROM users WHERE id = 2`, false)
		if err != nil {
			t.Fatal(err)
		}
		if s := find(plan.Steps, func(s db.PlanStep) bool { return s.FullScan }); s != nil {
			t.Errorf("full scan in a key lookup: %+v", s)
		}
	})
	t.Run("measured", func(t *testing.T) {
		plan, err := explain(t, `SELECT u.email, p.title FROM users u JOIN posts p ON p.user_id = u.id`, true)
		if !h.Plans.Measure {
			if !errors.Is(err, db.ErrCannotMeasure) {
				t.Errorf("err = %v, want ErrCannotMeasure", err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if !plan.Measured || find(plan.Steps, func(s db.PlanStep) bool { return s.Actual != nil && *s.Actual == 3 }) == nil {
			t.Errorf("no step with the 3 real rows in %+v", plan)
		}
	})
	t.Run("measuring never writes", func(t *testing.T) {
		if !h.Plans.Measure {
			t.Skip("nothing is run")
		}
		if _, err := explain(t, `DELETE FROM posts`, true); err == nil {
			t.Error("measured a delete")
		}
		if _, rows, _, _ := page(t, p, "posts", 10, 0, "", "asc", ""); len(rows) != 3 {
			t.Errorf("posts left: %d, want 3", len(rows))
		}
	})
	t.Run("a broken statement is an error", func(t *testing.T) {
		if _, err := explain(t, `SELECT nope FROM posts`, false); err == nil {
			t.Error("explained a missing column")
		}
	})
}

// find is the first step, depth first, that matches.
func find(steps []db.PlanStep, match func(db.PlanStep) bool) *db.PlanStep {
	for i := range steps {
		if match(steps[i]) {
			return &steps[i]
		}
		if s := find(steps[i].Children, match); s != nil {
			return s
		}
	}
	return nil
}
