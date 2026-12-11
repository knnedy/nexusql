package sqlite

import "testing"

func TestPlanStepFromDetail(t *testing.T) {
	cases := []struct {
		detail, op, table, alias, index string
		full                            bool
	}{
		{"SCAN b", "Scan", "", "b", "", true},
		{"SCAN TABLE books AS b", "Scan", "books", "b", "", true},
		{"SCAN b USING COVERING INDEX books_title", "Scan", "", "b", "books_title", false},
		{"SEARCH a USING INTEGER PRIMARY KEY (rowid=?)", "Search", "", "a", "", false},
		{"SEARCH o USING INDEX orders_customer (customer_id=?)", "Search", "", "o", "orders_customer", false},
		{"USE TEMP B-TREE FOR ORDER BY", "Use temp b-tree for order by", "", "", "", false},
	}
	for _, c := range cases {
		s := step(c.detail)
		if s.Op != c.op || s.Table != c.table || s.Alias != c.alias || s.Index != c.index || s.FullScan != c.full {
			t.Errorf("%q: %+v", c.detail, s)
		}
	}
}
