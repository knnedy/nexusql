package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
)

// A lower-case collation name goes bare, as MySQL prints it; any other is quoted, as Postgres
// folds a bare name to lower case.
func TestCollationNamesAreQuotedOnlyWhenNeeded(t *testing.T) {
	for _, c := range []struct {
		kind db.ProviderKind
		name string
		want string
	}{
		{db.ProviderKindMySQL, "utf8mb4_bin", "`code` varchar(20) COLLATE utf8mb4_bin"},
		{db.ProviderKindPostgres, "C", `"code" varchar(20) COLLATE "C"`},
		{db.ProviderKindPostgres, "en-x-icu", `"code" varchar(20) COLLATE "en-x-icu"`},
	} {
		ex, err := db.ExporterFor(c.kind)
		if err != nil {
			t.Fatal(err)
		}
		m := export.Build(&db.Schema{Tables: []db.Table{{Name: "sorted", Fields: []db.Field{
			{Name: "code", Type: db.FieldTypeVarchar, NativeType: "varchar(20)", Nullable: true, Collation: c.name},
		}}}}, ex)
		if got := export.SQL(m); !strings.Contains(got, c.want) {
			t.Errorf("%s: SQL lacks %s in:\n%s", c.kind, c.want, got)
		}
	}
}
