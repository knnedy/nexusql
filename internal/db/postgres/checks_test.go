package postgres

import (
	"slices"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// CHECK bodies as pg_get_expr prints them (Postgres 17).
func TestCleanReadsAllowedValues(t *testing.T) {
	cases := []struct {
		def, col string
		want     []string
	}{
		{`(t = ANY (ARRAY['x'::text, 'it''s'::text, 'y z'::text]))`, "t", []string{"x", "it's", "y z"}},
		{`((v)::text = ANY ((ARRAY['a'::character varying, 'b'::character varying])::text[]))`, "v", []string{"a", "b"}},
		{`("Odd Name" = ANY (ARRAY['m'::text, 'n'::text]))`, "Odd Name", []string{"m", "n"}},
		{`(one = 'solo'::text)`, "one", []string{"solo"}},
		{`(n = ANY (ARRAY[1, 2]))`, "n", nil},
		{`((r = ANY (ARRAY['a'::text, 'b'::text])) OR (r IS NULL))`, "r", nil},
		{`(t = ANY (ARRAY['x'::text]))`, "t", []string{"x"}},
	}
	for _, c := range cases {
		col, got, _ := db.AllowedIn(clean(db.Tokenize(c.def, sqlscan.Postgres)))
		if c.want != nil && col != c.col {
			t.Errorf("%s: column %q, want %q", c.def, col, c.col)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.def, got, c.want)
		}
	}
}

// A function call keeps its parentheses through clean, so length(col) is still read.
func TestCleanReadsLengths(t *testing.T) {
	for _, expr := range []string{"(length((code)::text) = 3)", "(char_length((code)::text) = 3)"} {
		col, r, ok := db.LengthOf(clean(db.Tokenize(expr, sqlscan.Postgres)))
		if !ok || col != "code" || r.Min == nil || *r.Min != 3 || r.Max == nil || *r.Max != 3 {
			t.Errorf("%s: %q %+v %v, want code 3..3", expr, col, r, ok)
		}
	}
}
