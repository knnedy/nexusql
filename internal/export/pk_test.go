package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	_ "github.com/knnedy/nexusql/internal/db/postgres"
	"github.com/knnedy/nexusql/internal/export"
)

// PRIMARY KEY (b, a) is a different index from (a, b), so exports keep the key order.
func TestCompositeKeyKeepsKeyOrder(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "pairs", PrimaryKey: []string{"b", "a"}, Fields: []db.Field{
		{Name: "a", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true},
		{Name: "b", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true},
	}}}}, ex)
	if l := line(export.SQL(m), "PRIMARY KEY"); l != `  PRIMARY KEY ("b", "a")` {
		t.Errorf("SQL: %q, want PRIMARY KEY (b, a)", l)
	}
	if l := line(export.Prisma(m), "@@id"); l != "  @@id([b, a])" {
		t.Errorf("Prisma: %q, want @@id([b, a])", l)
	}
	if l := line(export.DBML(m), "[pk]"); l != "    (b, a) [pk]" {
		t.Errorf("DBML: %q, want (b, a) [pk]", l)
	}
	if l := line(export.Drizzle(m), "primaryKey({"); !strings.Contains(l, "columns: [t.b, t.a]") {
		t.Errorf("Drizzle: %q, want columns: [t.b, t.a]", l)
	}
}
