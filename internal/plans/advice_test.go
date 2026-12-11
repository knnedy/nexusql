package plans_test

import (
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/plans"
)

type quoter struct{}

func (quoter) QuoteIdentifier(s string) string { return `"` + s + `"` }
func (quoter) QuoteTable(t db.Table) string    { return `"` + t.Name + `"` }

func f(n float64) *float64 { return &n }

var schema = &db.Schema{Tables: []db.Table{
	{Name: "customers", Fields: []db.Field{{Name: "id", IsPrimaryKey: true}, {Name: "country"}, {Name: "name"}, {Name: "note"}},
		Indexes: []db.Index{{Name: "customers_country_idx_old", Columns: []string{"name"}}}},
	{Name: "orders", Fields: []db.Field{{Name: "id", IsPrimaryKey: true}, {Name: "customer_id"}, {Name: "total"}, {Name: "note"}},
		Indexes: []db.Index{{Name: "orders_customer_idx", Columns: []string{"customer_id"}}}},
	{Name: "tags", Fields: []db.Field{{Name: "id", IsPrimaryKey: true}, {Name: "label"}}},
}}

var counts = map[string]db.RowCount{"customers": {Rows: 120000}, "orders": {Rows: 480000}, "tags": {Rows: 40}}

const sql = `SELECT c.name, count(*) FROM customers c JOIN orders o ON o.customer_id = c.id WHERE c.country = 'Kenya' GROUP BY c.name`

// estimated is the plan of sql as Postgres or MySQL gives it: the scan of customers costs most.
func estimated(alias, table, filter string) db.Plan {
	return db.Plan{Costs: true, Steps: []db.PlanStep{{Op: "Aggregate", Cost: f(1880), Rows: f(1900), Children: []db.PlanStep{
		{Op: "Nested loop", Cost: f(1850), Rows: f(12400), Children: []db.PlanStep{
			{Op: "Seq scan", Table: table, Alias: alias, Filter: filter, FullScan: true, Cost: f(1436), Rows: f(1900)},
			{Op: "Index scan", Table: "orders", Alias: "o", Index: "orders_customer_idx", Cost: f(258), Rows: f(6.5)},
		}},
	}}}}
}

func advise(plan db.Plan, sql string) *plans.Advice {
	plans.Resolve(&plan, sql, schema)
	return plans.Advise(plans.Input{Plan: plan, SQL: sql, Schema: schema, Counts: counts, Quoter: quoter{}, Statistics: "ANALYZE %s"})
}

func TestAnIndexForABigTableReadWhole(t *testing.T) {
	for name, plan := range map[string]db.Plan{
		"postgres": estimated("c", "customers", "(country = 'Kenya'::text)"),
		"mysql":    estimated("c", "", "(c.`country` = 'Kenya')"), // aliases only
	} {
		a := advise(plan, sql)
		if a == nil || a.Kind != "index" || a.Table != "customers" || a.Column != "country" {
			t.Fatalf("%s: %+v", name, a)
		}
		if a.SQL != `CREATE INDEX "customers_country_idx" ON "customers" ("country")` {
			t.Errorf("%s: SQL %s", name, a.SQL)
		}
		if a.TableRows != 120000 || a.Rows != 1900 || a.Share < 0.76 || a.Share > 0.77 {
			t.Errorf("%s: rows %d kept %v share %v (own cost 1436 - 0 of 1880)", name, a.TableRows, a.Rows, a.Share)
		}
		if len(a.Step) != 3 || a.Step[0] != 0 || a.Step[1] != 0 || a.Step[2] != 0 {
			t.Errorf("%s: step %v", name, a.Step)
		}
	}
}

func TestTheFilterComesFromTheStatementWhenThePlanHasNone(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Op: "Scan", Alias: "c", FullScan: true}, {Op: "Search", Alias: "o", Index: "orders_customer_idx"}}}
	if a := advise(plan, sql); a == nil || a.Kind != "index" || a.Column != "country" || a.Share != 0 {
		t.Fatalf("%+v", a)
	}
}

func TestNoIndexWhenOneAlreadyLeadsWithTheColumn(t *testing.T) {
	plan := estimated("o", "orders", "(customer_id = 7)")
	a := advise(plan, `SELECT * FROM orders o WHERE o.customer_id = 7`)
	if a != nil && a.Kind == "index" {
		t.Fatalf("an index that exists: %+v", a)
	}
}

func TestTheNameDoesNotClash(t *testing.T) {
	s := *schema
	s.Tables = append([]db.Table(nil), schema.Tables...)
	s.Tables[0].Indexes = append(s.Tables[0].Indexes, db.Index{Name: "customers_country_idx", Columns: []string{"name", "country"}})
	plan := estimated("c", "customers", "(country = 'Kenya'::text)")
	plans.Resolve(&plan, sql, &s)
	a := plans.Advise(plans.Input{Plan: plan, SQL: sql, Schema: &s, Counts: counts, Quoter: quoter{}})
	if a == nil || a.SQL != `CREATE INDEX "customers_country_idx2" ON "customers" ("country")` {
		t.Fatalf("%+v", a)
	}
}

func TestASmallTableIsFineReadWhole(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Op: "Scan", Alias: "tags", FullScan: true}}}
	a := advise(plan, `SELECT * FROM tags WHERE label = 'x'`)
	if a == nil || a.Kind != "small" || a.Table != "tags" || a.TableRows != 40 {
		t.Fatalf("%+v", a)
	}
}

func TestAGuessFarOffMeansStaleStatistics(t *testing.T) {
	plan := db.Plan{Measured: true, Costs: true, Steps: []db.PlanStep{{Op: "Nested loop", Cost: f(96), Rows: f(78), Actual: f(12377), Children: []db.PlanStep{
		{Op: "Index scan", Table: "customers", Alias: "c", Index: "customers_country_idx", Cost: f(20), Rows: f(12), Actual: f(1904)},
		{Op: "Index scan", Table: "orders", Alias: "o", Cost: f(60), Rows: f(6.5), Actual: f(6.5), Loops: 1904},
	}}}}
	a := advise(plan, sql)
	if a == nil || a.Kind != "stale" || a.Table != "customers" || a.Guess != 12 || a.Got != 1904 || a.SQL != `ANALYZE "customers"` {
		t.Fatalf("%+v", a)
	}
	if len(a.Step) != 2 || a.Step[1] != 0 {
		t.Errorf("step %v", a.Step)
	}
}

func TestNothingToSay(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Op: "Search", Alias: "o", Index: "orders_customer_idx"}}}
	if a := advise(plan, `SELECT * FROM orders o WHERE customer_id = 1`); a != nil {
		t.Fatalf("%+v", a)
	}
}

func TestAliasesResolveToTablesOfTheSchemaOnly(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Alias: "c"}, {Alias: "x"}, {Alias: "orders"}}}
	plans.Resolve(&plan, `SELECT * FROM customers AS c JOIN nowhere x ON 1 = 1 JOIN orders ON true`, schema)
	if plan.Steps[0].Table != "customers" || plan.Steps[1].Table != "" || plan.Steps[2].Table != "orders" {
		t.Fatalf("%+v", plan.Steps)
	}
}

func TestABigTableReadWholeWithNothingToFilterGetsNoAdvice(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Op: "Scan", Alias: "customers", FullScan: true}}}
	if a := advise(plan, `SELECT * FROM customers`); a != nil {
		t.Fatalf("%+v", a)
	}
}

func TestAnIndexComesBeforeASmallTable(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Op: "Scan", Alias: "tags", FullScan: true}, {Op: "Scan", Alias: "c", FullScan: true}}}
	if a := advise(plan, `SELECT * FROM tags, customers c WHERE c.country = 'x'`); a == nil || a.Kind != "index" {
		t.Fatalf("%+v", a)
	}
}

func TestTheColumnBelongsToTheTableRead(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Op: "Scan", Alias: "c", FullScan: true}}}
	a := advise(plan, `SELECT * FROM customers c JOIN orders o ON o.customer_id = c.id WHERE o.note = 'x' AND c.country = 'y'`)
	if a == nil || a.Column != "country" {
		t.Fatalf("%+v", a)
	}
}

func TestThePrimaryKeyNeedsNoIndex(t *testing.T) {
	plan := estimated("c", "customers", "(id = 5)")
	if a := advise(plan, `SELECT * FROM customers c WHERE id = 5`); a != nil && a.Kind == "index" {
		t.Fatalf("%+v", a)
	}
}

func TestAFewRowsOffIsNotStale(t *testing.T) {
	plan := db.Plan{Measured: true, Steps: []db.PlanStep{{Op: "Index scan", Table: "customers", Rows: f(2), Actual: f(30)}}}
	if a := advise(plan, `SELECT * FROM customers`); a != nil && a.Kind == "stale" {
		t.Fatalf("%+v", a)
	}
}

func TestAMeasuredShareIsTimeLessTheInputs(t *testing.T) {
	plan := db.Plan{Measured: true, Costs: true, Steps: []db.PlanStep{{Op: "Sort", Cost: f(100), Time: f(10), Children: []db.PlanStep{
		{Op: "Bitmap heap scan", Table: "customers", Cost: f(90), Time: f(8), Rows: f(12), Actual: f(1904), Children: []db.PlanStep{
			{Op: "Bitmap index scan", Index: "customers_country_idx", Cost: f(5), Time: f(3)},
		}},
	}}}}
	a := advise(plan, `SELECT * FROM customers ORDER BY name`)
	if a == nil || a.Kind != "stale" || a.Share != 0.5 {
		t.Fatalf("%+v: want stale with share (8 - 3) / 10", a)
	}
}

func TestAMeasuredIndexAdviceKeepsTheRealRows(t *testing.T) {
	plan := estimated("c", "customers", "(country = 'Kenya'::text)")
	plan.Measured = true
	plan.Steps[0].Children[0].Children[0].Actual = f(2000)
	if a := advise(plan, sql); a == nil || a.Kind != "index" || a.Rows != 2000 {
		t.Fatalf("%+v", a)
	}
}

func TestAKeywordIsNoAlias(t *testing.T) {
	plan := db.Plan{Steps: []db.PlanStep{{Alias: "c"}, {Alias: "o"}}}
	plans.Resolve(&plan, `SELECT o.total, c.name FROM customers c JOIN orders o ON o.customer_id = c.id`, schema)
	if plan.Steps[0].Table != "customers" || plan.Steps[1].Table != "orders" {
		t.Fatalf("%+v", plan.Steps)
	}
}
