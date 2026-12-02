package export_test

import (
	"fmt"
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

// GORM and TypeORM key a table in column order, so a key in another order is noted above it.
func TestColumnOrderFormatsNoteTheKeyOrder(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	build := func(key ...string) *export.Model {
		return export.Build(&db.Schema{Tables: []db.Table{{Name: "pairs", PrimaryKey: key, Fields: []db.Field{
			{Name: "a", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true},
			{Name: "b", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true},
		}}}}, ex)
	}
	want := `// The database's primary key is ("b", "a"); %s writes key columns in column order.`
	for _, c := range []struct {
		format string
		render func(*export.Model) string
	}{{"GORM", export.GORM}, {"TypeORM", export.TypeORM}} {
		if got, w := c.render(build("b", "a")), fmt.Sprintf(want, c.format); !strings.Contains(got, w) {
			t.Errorf("%s lacks %q in:\n%s", c.format, w, got)
		}
		if got := c.render(build("a", "b")); strings.Contains(got, "primary key is") {
			t.Errorf("%s notes a key already in column order:\n%s", c.format, got)
		}
	}
}
