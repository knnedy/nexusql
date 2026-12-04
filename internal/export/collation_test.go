package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	_ "github.com/knnedy/nexusql/internal/db/sqlite"
	"github.com/knnedy/nexusql/internal/export"
)

// A collation name that is a plain word goes bare, as each database prints it, except an upper
// case one on Postgres, which folds a bare name to lower case.
func TestCollationNamesAreQuotedOnlyWhenNeeded(t *testing.T) {
	for _, c := range []struct {
		kind db.ProviderKind
		name string
		want string
	}{
		{db.ProviderKindMySQL, "utf8mb4_bin", "`code` varchar(20) COLLATE utf8mb4_bin"},
		{db.ProviderKindPostgres, "C", `"code" varchar(20) COLLATE "C"`},
		{db.ProviderKindPostgres, "en-x-icu", `"code" varchar(20) COLLATE "en-x-icu"`},
		{db.ProviderKindSQLite, "NOCASE", `"code" varchar(20) COLLATE NOCASE`},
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

// Formats without collations keep one as a comment on the column.
func TestFormatsWithoutCollationsNoteThem(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindMySQL)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "sorted", PrimaryKey: []string{"id"}, Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "int", IsPrimaryKey: true},
		{Name: "code", Type: db.FieldTypeVarchar, NativeType: "varchar(20)", Nullable: true, Collation: "utf8mb4_bin"},
	}}}}, ex)
	for _, c := range []struct{ format, got, suffix string }{
		{"Prisma", line(export.Prisma(m), "code "), " // COLLATE utf8mb4_bin in the database"},
		{"Drizzle", line(export.Drizzle(m), "code:"), ", // COLLATE utf8mb4_bin in the database"},
		{"DBML", line(export.DBML(m), "code "), "[note: 'COLLATE utf8mb4_bin']"},
	} {
		if !strings.HasSuffix(c.got, c.suffix) {
			t.Errorf("%s: %q, want it to end %q", c.format, c.got, c.suffix)
		}
	}
}

// A table's own default collation is recreated, so columns added later take it too.
func TestTableCollationIsRecreated(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindMySQL)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "ledger", Collation: "utf8mb4_bin", Fields: []db.Field{
		{Name: "note", Type: db.FieldTypeVarchar, NativeType: "varchar(20)", Nullable: true, Collation: "utf8mb4_bin"},
	}}}}, ex)
	want := "CREATE TABLE `ledger` (\n  `note` varchar(20) COLLATE utf8mb4_bin\n) COLLATE utf8mb4_bin;"
	if got := export.SQL(m); !strings.Contains(got, want) {
		t.Errorf("SQL lacks\n%s\nin:\n%s", want, got)
	}
	if got, _ := export.TableSQL(m, "ledger"); !strings.Contains(got, ") COLLATE utf8mb4_bin;") {
		t.Errorf("TableSQL lacks the table collation:\n%s", got)
	}
}
