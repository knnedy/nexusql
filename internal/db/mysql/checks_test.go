package mysql

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// CHECK_CLAUSE as MySQL 8.4 stores it: quotes backslash-escaped, with
// charset introducers; an unescaped clause is read the same way.
func TestCleanReadsAllowedValues(t *testing.T) {
	cases := []struct {
		clause, col string
		want        []string
	}{
		{"(`t` in (_utf8mb4\\'x\\',_utf8mb4\\'it\\\\\\'s\\',_utf8mb4\\'y z\\'))", "t", []string{"x", "it's", "y z"}},
		{"(`t` in (_utf8mb4'x',_utf8mb4'it\\'s'))", "t", []string{"x", "it's"}},
		{"(`Odd Name` in (_latin1\\'m\\',_latin1\\'n\\'))", "odd name", []string{"m", "n"}},
		{"(`one` = _utf8mb4\\'solo\\')", "ONE", []string{"solo"}},
		{"(`n` in (1,2))", "n", nil},
		{"((`r` in (_utf8mb4\\'a\\',_utf8mb4\\'b\\')) or (`r` is null))", "r", nil},
	}
	for _, c := range cases {
		col, got, _ := db.AllowedIn(clean(db.Tokenize(unescapeClause(c.clause), sqlscan.MySQL)))
		if c.want != nil && !strings.EqualFold(col, c.col) {
			t.Errorf("%s: column %q, want %q", c.clause, col, c.col)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.clause, got, c.want)
		}
	}
}

// MariaDB 11.4 writes a date bound as TIMESTAMP/*WITH LOCAL TIME ZONE*/'...'.
func TestCleanReadsTypedDateLiterals(t *testing.T) {
	for _, clause := range []string{
		"`at` > TIMESTAMP/*WITH LOCAL TIME ZONE*/'2031-06-01 12:00:00'",
		"`at` > '2031-06-01 12:00:00'",
	} {
		col, r, ok := db.RangeOf(clean(db.Tokenize(clause, sqlscan.MySQL)))
		want := float64(time.Date(2031, 6, 1, 12, 0, 0, 0, time.UTC).Unix())
		if !ok || col != "at" || r.Min == nil || *r.Min != want || !r.MinExclusive {
			t.Errorf("%s: %s %+v %v, want at > 2031-06-01 12:00", clause, col, r, ok)
		}
	}
}
