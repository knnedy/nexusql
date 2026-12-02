package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
)

// Formats without a native form keep an index as its SQL in a comment; SQL writes it whole.
func TestAnIndexAFormatCannotDeclareStaysAsItsSQL(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindSQLite)
	if err != nil {
		t.Fatal(err)
	}
	fields := []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "INTEGER", IsPrimaryKey: true},
		{Name: "a", Type: db.FieldTypeInteger, NativeType: "INTEGER", Nullable: true},
	}
	schema := &db.Schema{Tables: []db.Table{
		{Name: "calc", PrimaryKey: []string{"id"}, Fields: fields, Indexes: []db.Index{
			{Name: "by_sum", Parts: []db.IndexPart{{Expr: "a + 1"}}, Columns: []string{}},
		}},
		{Name: "live", PrimaryKey: []string{"id"}, Fields: fields, Indexes: []db.Index{
			{Name: "by_a", Parts: []db.IndexPart{{Column: "a"}}, Columns: []string{"a"}, Where: "a > 0"},
			{Name: "ghost", Parts: []db.IndexPart{{Column: "gone"}}, Columns: []string{"gone"}},
		}},
	}}
	m := export.Build(schema, ex)

	sql := export.SQL(m)
	for _, want := range []string{
		`CREATE INDEX "by_sum" ON "calc" ((a + 1));`,
		`CREATE INDEX "by_a" ON "live" ("a") WHERE a > 0;`,
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("SQL lacks %s:\n%s", want, sql)
		}
	}
	if strings.Contains(sql, "ghost") {
		t.Errorf("SQL kept an index on a column the table lacks:\n%s", sql)
	}

	prisma := export.Prisma(m)
	for _, want := range []string{
		"// Prisma cannot declare this index; add it in a migration:\n// CREATE INDEX \"by_sum\" ON \"calc\" ((a + 1));\nmodel calc {",
		"// Prisma cannot declare this index; add it in a migration:\n// CREATE INDEX \"by_a\" ON \"live\" (\"a\") WHERE a > 0;\nmodel live {",
	} {
		if !strings.Contains(prisma, want) {
			t.Errorf("Prisma lacks\n%s\nin:\n%s", want, prisma)
		}
	}
	if strings.Contains(prisma, "@@index") {
		t.Errorf("Prisma declared an index it cannot express:\n%s", prisma)
	}
}

// GORM splits index settings on commas; one inside a WHERE or an expression is escaped.
func TestGORMEscapesCommasInIndexSettings(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindSQLite)
	if err != nil {
		t.Fatal(err)
	}
	schema := &db.Schema{Tables: []db.Table{{Name: "calc", PrimaryKey: []string{"id"}, Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "INTEGER", IsPrimaryKey: true},
		{Name: "a", Type: db.FieldTypeInteger, NativeType: "INTEGER", Nullable: true},
	}, Indexes: []db.Index{
		{Name: "by_sum", Parts: []db.IndexPart{{Expr: "coalesce(a, 0)"}}, Columns: []string{}},
		{Name: "by_a", Parts: []db.IndexPart{{Column: "a"}}, Columns: []string{"a"}, Where: "a IN (1, 2)"},
	}}}}
	out := export.GORM(export.Build(schema, ex))
	for _, want := range []string{
		`index:by_sum,priority:1,expression:(coalesce(a\\, 0))`,
		`index:by_a,priority:1,where:a IN (1\\, 2)`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("GORM lacks %s:\n%s", want, out)
		}
	}
}
