package db_test

import (
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func TestAPlainIndexIsAscendingColumnsOverEveryRow(t *testing.T) {
	col := func(name string) db.IndexPart { return db.IndexPart{Column: name} }
	for _, c := range []struct {
		name  string
		ix    db.Index
		plain bool
	}{
		{"columns", db.Index{Parts: []db.IndexPart{col("a"), col("b")}}, true},
		{"descending", db.Index{Parts: []db.IndexPart{col("a"), {Column: "b", Desc: true}}}, false},
		{"expression", db.Index{Parts: []db.IndexPart{col("a"), {Expr: "b + 1"}}}, false},
		{"partial", db.Index{Parts: []db.IndexPart{col("a")}, Where: "a > 0"}, false},
	} {
		if got := c.ix.Plain(); got != c.plain {
			t.Errorf("%s: Plain() = %v, want %v", c.name, got, c.plain)
		}
	}
}
