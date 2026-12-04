package db_test

import (
	"slices"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

func TestRangeOf(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	for _, c := range []struct {
		expr string
		col  string
		want db.Range
	}{
		{"rating BETWEEN 1 AND 5", "rating", db.Range{Min: f(1), Max: f(5)}},
		{"((rating >= 1) AND (rating <= 5))", "rating", db.Range{Min: f(1), Max: f(5)}}, // as Postgres prints BETWEEN
		{"price > 0", "price", db.Range{Min: f(0), MinExclusive: true}},
		{"`qty` < 1000", "qty", db.Range{Max: f(1000), MaxExclusive: true}},
		{"-10 <= t", "t", db.Range{Min: f(-10)}},
		{"(low < '-100')", "low", db.Range{Max: f(-100), MaxExclusive: true}},   // Postgres, after its casts are stripped
		{"(`low` < -(100))", "low", db.Range{Max: f(-100), MaxExclusive: true}}, // MySQL
		{"pct >= 0.5 AND pct <= 99.5", "pct", db.Range{Min: f(0.5), Max: f(99.5)}},
		{"(qty = 5)", "qty", db.Range{Min: f(5), Max: f(5)}},
		{"5 = qty", "qty", db.Range{Min: f(5), Max: f(5)}},
	} {
		col, got, ok := db.RangeOf(db.Tokenize(c.expr, sqlscan.MySQL))
		if !ok || col != c.col || !same(got, c.want) {
			t.Errorf("%s: %q %+v %v, want %q %+v", c.expr, col, show(got), ok, c.col, show(c.want))
		}
	}
	for _, expr := range []string{"a > b", "a > 0 OR a < -5", "a > 0 AND b < 5", "a IN (1, 2)", "length(a) > 3", "a BETWEEN 1 AND b"} {
		if col, r, ok := db.RangeOf(db.Tokenize(expr, sqlscan.MySQL)); ok {
			t.Errorf("%s: read as %q %+v, want no range", expr, col, show(r))
		}
	}
}

func TestLengthOf(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	for _, c := range []struct {
		expr string
		col  string
		want db.Range
	}{
		{"length(code) = 3", "code", db.Range{Min: f(3), Max: f(3)}},
		{"(char_length(`code`) = 3)", "code", db.Range{Min: f(3), Max: f(3)}}, // MySQL
		{"octet_length(`code`) = 3", "code", db.Range{Min: f(3), Max: f(3)}},  // MariaDB
		{"(length((code)) = 3)", "code", db.Range{Min: f(3), Max: f(3)}},      // Postgres, after its casts are stripped
		{"length(name) > 0", "name", db.Range{Min: f(0), MinExclusive: true}},
		{"CHARACTER_LENGTH(pin) BETWEEN 4 AND 6", "pin", db.Range{Min: f(4), Max: f(6)}},
		{"length(pin) >= 4 AND length(pin) <= 6", "pin", db.Range{Min: f(4), Max: f(6)}},
	} {
		col, got, ok := db.LengthOf(db.Tokenize(c.expr, sqlscan.MySQL))
		if !ok || col != c.col || !same(got, c.want) {
			t.Errorf("%s: %q %+v %v, want %q %+v", c.expr, col, show(got), ok, c.col, show(c.want))
		}
	}
	for _, expr := range []string{"code = 3", "length(a) > b", "length(a) > 0 AND length(b) > 0", "length(a) > 0 AND a > 5", "upper(a) = 3", "length(a || b) = 3"} {
		if col, r, ok := db.LengthOf(db.Tokenize(expr, sqlscan.MySQL)); ok {
			t.Errorf("%s: read as %q %+v, want no length", expr, col, show(r))
		}
	}
}

func TestOrderOf(t *testing.T) {
	for expr, want := range map[string]db.Order{
		"lo <= hi":              {Low: "lo", High: "hi"},
		"(ends_at > starts_at)": {Low: "starts_at", High: "ends_at", Strict: true},
		"`a` < `b`":             {Low: "a", High: "b", Strict: true},
		"b >= a":                {Low: "a", High: "b"},
	} {
		if got, ok := db.OrderOf(db.Tokenize(expr, sqlscan.MySQL)); !ok || got != want {
			t.Errorf("%s: %+v %v, want %+v", expr, got, ok, want)
		}
	}
	for _, expr := range []string{"a > 0", "a <> b", "a = b", "a + 1 < b", "a < b AND b < c", "5 < 6"} {
		if got, ok := db.OrderOf(db.Tokenize(expr, sqlscan.MySQL)); ok {
			t.Errorf("%s: read as %+v, want no order", expr, got)
		}
	}
}

func same(a, b db.Range) bool {
	eq := func(x, y *float64) bool { return (x == nil) == (y == nil) && (x == nil || *x == *y) }
	return eq(a.Min, b.Min) && eq(a.Max, b.Max) && a.MinExclusive == b.MinExclusive && a.MaxExclusive == b.MaxExclusive
}

func show(r db.Range) [4]any {
	v := func(p *float64) any {
		if p == nil {
			return nil
		}
		return *p
	}
	return [4]any{v(r.Min), r.MinExclusive, v(r.Max), r.MaxExclusive}
}

// A comparison with a word that is not a column, such as CURRENT_DATE, orders nothing.
func TestApplyChecksOrdersOnlyColumns(t *testing.T) {
	tbl := db.Table{
		Fields: []db.Field{{Name: "born"}, {Name: "Lo"}, {Name: "hi"}},
		Checks: []db.Check{{Expr: "born < CURRENT_DATE"}, {Expr: "lo <= HI"}},
	}
	tbl.ApplyChecks(sqlscan.SQLite, nil)
	if want := []db.Order{{Low: "Lo", High: "hi"}}; !slices.Equal(tbl.Ordered, want) {
		t.Fatalf("Ordered = %+v, want %+v", tbl.Ordered, want)
	}
}
