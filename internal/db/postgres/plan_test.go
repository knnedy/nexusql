package postgres

import (
	"encoding/json"
	"testing"
)

func TestPlanStepFromJSON(t *testing.T) {
	var n node
	err := json.Unmarshal([]byte(`{"Node Type": "Nested Loop", "Join Type": "Left", "Total Cost": 20.5, "Plan Rows": 7,
		"Actual Rows": 3, "Actual Loops": 1, "Actual Total Time": 0.5, "Plans": [
		{"Node Type": "Seq Scan", "Relation Name": "users", "Alias": "u", "Total Cost": 4, "Plan Rows": 2,
		 "Filter": "(name = 'Ada'::text)", "Rows Removed by Filter": 5, "Actual Rows": 1, "Actual Loops": 1, "Actual Total Time": 0.1},
		{"Node Type": "Index Scan", "Relation Name": "posts", "Alias": "posts", "Index Name": "posts_user_idx",
		 "Index Cond": "(user_id = u.id)", "Total Cost": 8, "Plan Rows": 3, "Actual Rows": 3, "Actual Loops": 4, "Actual Total Time": 0.05}]}`), &n)
	if err != nil {
		t.Fatal(err)
	}
	s := n.step()
	if s.Op != "Nested loop" || s.Detail[0] != "left join" || *s.Cost != 20.5 || *s.Rows != 7 {
		t.Errorf("root %+v", s)
	}
	scan, idx := s.Children[0], s.Children[1]
	if !scan.FullScan || scan.Table != "users" || scan.Alias != "u" || scan.Filter != "(name = 'Ada'::text)" {
		t.Errorf("scan %+v", scan)
	}
	if scan.Detail[len(scan.Detail)-1] != "5 rows dropped by the filter" {
		t.Errorf("scan detail %q", scan.Detail)
	}
	if idx.FullScan || idx.Alias != "" || idx.Index != "posts_user_idx" || idx.Loops != 4 || *idx.Time != 0.2 {
		t.Errorf("index scan %+v, time %v (0.05 ms a run, 4 runs)", idx, *idx.Time)
	}
}
