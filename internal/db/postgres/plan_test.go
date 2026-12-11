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
	if len(scan.Detail) != 1 || scan.Detail[0] != "5 rows dropped by the filter" {
		t.Errorf("scan detail %q", scan.Detail)
	}
	if idx.FullScan || idx.Alias != "" || idx.Index != "posts_user_idx" || idx.Loops != 4 || *idx.Time != 0.2 {
		t.Errorf("index scan %+v, time %v (0.05 ms a run, 4 runs)", idx, *idx.Time)
	}
	// The inner side is priced per run, and runs once for each of the 2 rows expected outside.
	if *idx.Cost != 16 || *scan.Cost != 4 {
		t.Errorf("costs: lookup %v, want 8 a run x 2; scan %v", *idx.Cost, *scan.Cost)
	}
}

// Workers run side by side: each is a loop, timed on average, so the time is not every loop's.
// The scan ran in two of the three processes (the leader took no part).
func TestParallelPlanTimes(t *testing.T) {
	var n node
	err := json.Unmarshal([]byte(`{"Node Type": "Gather", "Total Cost": 90, "Plan Rows": 9, "Workers Launched": 2,
		"Actual Rows": 9000, "Actual Loops": 1, "Actual Total Time": 30, "Plans": [
		{"Node Type": "Hash Join", "Total Cost": 80, "Plan Rows": 3, "Actual Rows": 3000, "Actual Loops": 3, "Actual Total Time": 25, "Plans": [
			{"Node Type": "Seq Scan", "Relation Name": "orders", "Total Cost": 60, "Plan Rows": 3, "Actual Rows": 160000, "Actual Loops": 2, "Actual Total Time": 30},
			{"Node Type": "Index Scan", "Relation Name": "users", "Index Name": "users_pkey", "Total Cost": 5, "Plan Rows": 1, "Actual Rows": 1, "Actual Loops": 3000, "Actual Total Time": 0.001}]}]}`), &n)
	if err != nil {
		t.Fatal(err)
	}
	s := n.step()
	join, scan, lookup := s.Children[0], s.Children[0].Children[0], s.Children[0].Children[1]
	if *s.Time != 30 || *join.Time != 25 || *scan.Time != 20 {
		t.Errorf("times %v %v %v, want 30 25 20", *s.Time, *join.Time, *scan.Time)
	}
	if join.Loops != 1 || scan.Loops != 1 || scan.Detail[len(scan.Detail)-1] != "3 processes; rows are per process" {
		t.Errorf("join %+v scan %+v", join, scan)
	}
	if *lookup.Cost != 5 { // a hash join's sides run once
		t.Errorf("lookup cost %v", *lookup.Cost)
	}
	if lookup.Loops != 1000 || *lookup.Time != 1 {
		t.Errorf("lookup loops %v time %v, want 1000 runs a process, 1 ms", lookup.Loops, *lookup.Time)
	}
}
