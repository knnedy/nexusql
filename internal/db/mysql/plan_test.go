package mysql

import (
	"math"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func TestTreePlan(t *testing.T) {
	plan := treePlan([]string{
		"-> Sort: u.email DESC  (cost=2.1..9.5 rows=3) (actual time=0.2..0.3 rows=3 loops=1)",
		"    -> Nested loop inner join  (cost=4.1 rows=3) (actual time=0.1..0.2 rows=3 loops=1)",
		"        -> Filter: (u.`name` = 'Ada')  (cost=1.2 rows=2) (actual time=0.05..0.06 rows=1 loops=1)",
		"            -> Table scan on u  (cost=1.2 rows=3) (actual time=0.04..0.05 rows=3 loops=1)",
		"        -> Index lookup on p using posts_user_idx (user_id=u.id)  (cost=0.3 rows=3) (actual time=0.01..0.02 rows=3 loops=4)",
	})
	if len(plan.Steps) != 1 || !plan.Costs || plan.Time != 0.3 {
		t.Fatalf("plan %+v", plan)
	}
	sort := plan.Steps[0]
	if sort.Op != "Sort" || sort.Detail[0] != "by u.email DESC" || *sort.Cost != 9.5 || *sort.Actual != 3 {
		t.Errorf("sort %+v", sort)
	}
	join := sort.Children[0]
	filter, lookup := join.Children[0], join.Children[1]
	scan := filter.Children[0]
	if !scan.FullScan || scan.Alias != "u" || scan.Filter != "(u.`name` = 'Ada')" || *scan.Rows != 3 {
		t.Errorf("scan %+v", scan)
	}
	if lookup.Op != "Index lookup" || lookup.Alias != "p" || lookup.Index != "posts_user_idx" ||
		lookup.Detail[0] != "(user_id=u.id)" || lookup.FullScan || math.Abs(*lookup.Time-0.08) > 1e-9 {
		t.Errorf("lookup %+v time %v", lookup, *lookup.Time)
	}
	if math.Abs(*lookup.Cost-0.6) > 1e-9 || *filter.Cost != 1.2 { // 0.3 a lookup, one per row of the filter
		t.Errorf("costs: lookup %v filter %v", *lookup.Cost, *filter.Cost)
	}
}

func TestTabularPlan(t *testing.T) {
	res := db.QueryResult{
		Columns: []string{"id", "select_type", "table", "type", "possible_keys", "key", "key_len", "ref", "rows", "r_rows", "Extra"},
		Rows: [][]any{
			{int64(1), "SIMPLE", "u", "ALL", nil, nil, nil, nil, int64(3), "3.00", "Using where"},
			{int64(1), "SIMPLE", "p", "ref", "posts_user_idx", "posts_user_idx", "4", "test.u.id", int64(1), "1.00", nil},
		},
	}
	plan := tabularPlan(res, true)
	u, p := plan.Steps[0], plan.Steps[1]
	if !u.FullScan || u.Op != "Table scan" || u.Alias != "u" || *u.Rows != 3 || *u.Actual != 3 || u.Detail[0] != "using where" {
		t.Errorf("u %+v", u)
	}
	if p.FullScan || p.Op != "Index lookup" || p.Index != "posts_user_idx" || p.Detail[0] != "by test.u.id" {
		t.Errorf("p %+v", p)
	}
	if plan.Costs || !plan.Measured || plan.Raw == "" {
		t.Errorf("plan %+v", plan)
	}
}

func TestHashJoinSidesRunOnce(t *testing.T) {
	plan := treePlan([]string{
		"-> Inner hash join (o.customer_id = c.id)  (cost=10 rows=20)",
		"    -> Table scan on o  (cost=2 rows=20)",
		"    -> Hash",
		"        -> Table scan on c  (cost=1 rows=5)",
	})
	if c := *plan.Steps[0].Children[1].Children[0].Cost; c != 1 {
		t.Errorf("built once, cost %v", c)
	}
}
