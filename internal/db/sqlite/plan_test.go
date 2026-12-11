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

// Names keep the case they were written in, in the step and in the raw plan.
func TestPlanKeepsSQLiteWords(t *testing.T) {
	if s := step("SEARCH p USING INDEX Pets_Name (name=?)"); s.Index != "Pets_Name" || s.Detail[0] != "USING INDEX Pets_Name (name=?)" {
		t.Errorf("%+v", s)
	}
	raw := rawTree([]planRow{{2, 0, "SCAN b"}, {3, 0, "SEARCH Authors USING INDEX Authors_Id (id=?)"}, {5, 3, "CORRELATED SCALAR SUBQUERY 1"}, {7, 0, "USE TEMP B-TREE FOR ORDER BY"}}, 0, "")
	want := "|--SCAN b\n|--SEARCH Authors USING INDEX Authors_Id (id=?)\n|  `--CORRELATED SCALAR SUBQUERY 1\n`--USE TEMP B-TREE FOR ORDER BY\n"
	if raw != want {
		t.Errorf("raw\n%s\nwant\n%s", raw, want)
	}
}
