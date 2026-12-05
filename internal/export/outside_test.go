package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
)

func outsideSchema(t *testing.T) *export.Model {
	t.Helper()
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	return export.Build(&db.Schema{
		Tables: []db.Table{{Name: "orders", PrimaryKey: []string{"id"}, Fields: []db.Field{
			{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true},
			{Name: "buyer", Type: db.FieldTypeInteger, NativeType: "integer", Nullable: true, IsForeignKey: true},
		}}},
		Outside: []db.Relation{{ConstraintName: "orders_buyer", SourceTable: "orders", SourceField: "buyer",
			TargetSchema: "billing", TargetTable: "users", TargetField: "id",
			SourceFields: []string{"buyer"}, TargetFields: []string{"id"}, OnDelete: db.SetNull, OnUpdate: db.NoAction}},
	}, ex)
}

// A key into another schema is kept, commented out: the export does not create that schema's
// tables, so running it as is would fail.
func TestSQLKeepsKeysIntoOtherSchemasAsComments(t *testing.T) {
	got := export.SQL(outsideSchema(t))
	want := `-- ALTER TABLE "orders" ADD CONSTRAINT "orders_buyer" FOREIGN KEY ("buyer") REFERENCES "billing"."users" ("id") ON DELETE SET NULL;`
	if !strings.Contains(got, want) || !strings.Contains(got, "other schemas") {
		t.Errorf("SQL lacks\n%s\nin:\n%s", want, got)
	}
	for line := range strings.Lines(got) {
		if strings.Contains(line, `"billing"`) && !strings.HasPrefix(line, "--") {
			t.Errorf("uncommented line names the other schema: %s", line)
		}
	}
}

func TestFormatsNoteKeysIntoOtherSchemas(t *testing.T) {
	m := outsideSchema(t)
	for name, got := range map[string]string{
		"Prisma": export.Prisma(m), "DBML": export.DBML(m), "Drizzle": export.Drizzle(m),
		"TypeORM": export.TypeORM(m), "GORM": export.GORM(m), "SQLAlchemy": export.SQLAlchemy(m),
	} {
		if !strings.Contains(got, `REFERENCES "billing"."users" ("id")`) {
			t.Errorf("%s does not note the key into billing:\n%s", name, got)
		}
	}
}
