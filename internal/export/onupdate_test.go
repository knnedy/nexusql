package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	_ "github.com/knnedy/nexusql/internal/db/mysql"
	"github.com/knnedy/nexusql/internal/export"
)

// line is the line of s holding sub; "" when none does.
func line(s, sub string) string {
	for l := range strings.Lines(s) {
		if strings.Contains(l, sub) {
			return strings.TrimRight(l, "\n")
		}
	}
	return ""
}

// Drizzle declares ON UPDATE only as onUpdateNow() on a timestamp; elsewhere a comment keeps it.
func TestDrizzleKeepsOnUpdate(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindMySQL)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "stamped", PrimaryKey: []string{"id"}, Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "int", IsPrimaryKey: true},
		{Name: "changed", Type: db.FieldTypeTimestamp, NativeType: "timestamp", Nullable: true, OnUpdate: "CURRENT_TIMESTAMP"},
		{Name: "precise", Type: db.FieldTypeTimestamp, NativeType: "datetime(3)", Nullable: true, OnUpdate: "CURRENT_TIMESTAMP(3)"},
	}}}}, ex)
	got := export.Drizzle(m)
	if l := line(got, "changed:"); !strings.HasSuffix(l, ".onUpdateNow(),") {
		t.Errorf("changed: %q, want .onUpdateNow()", l)
	}
	if l := line(got, "precise:"); !strings.HasSuffix(l, ", // the database sets it to CURRENT_TIMESTAMP(3) on every update") {
		t.Errorf("precise: %q, want a comment with its ON UPDATE", l)
	}
}

// Prisma's @updatedAt is its form of ON UPDATE CURRENT_TIMESTAMP, set by Prisma Client.
func TestPrismaMarksOnUpdateColumnsUpdatedAt(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindMySQL)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "stamped", PrimaryKey: []string{"id"}, Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "int", IsPrimaryKey: true},
		{Name: "changed", Type: db.FieldTypeTimestamp, NativeType: "timestamp", Nullable: true, OnUpdate: "CURRENT_TIMESTAMP"},
		{Name: "made", Type: db.FieldTypeTimestamp, NativeType: "timestamp", Nullable: true},
	}}}}, ex)
	got := export.Prisma(m)
	if l := line(got, "changed "); !strings.Contains(l, "@updatedAt") {
		t.Errorf("changed: %q, want @updatedAt", l)
	}
	if l := line(got, "made "); strings.Contains(l, "@updatedAt") {
		t.Errorf("made: %q, want no @updatedAt", l)
	}
}

// DBML has no ON UPDATE; the column note keeps it, after any comment.
func TestDBMLNotesOnUpdate(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindMySQL)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "stamped", PrimaryKey: []string{"id"}, Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "int", IsPrimaryKey: true},
		{Name: "changed", Type: db.FieldTypeTimestamp, NativeType: "timestamp", Nullable: true, OnUpdate: "CURRENT_TIMESTAMP", Comment: "Last edit"},
	}}}}, ex)
	if l := line(export.DBML(m), "changed "); !strings.HasSuffix(l, "[note: '''Last edit") {
		t.Errorf("changed: %q, want the comment opening its note", l)
	}
	if got := export.DBML(m); !strings.Contains(got, "Last edit\nON UPDATE CURRENT_TIMESTAMP''']") {
		t.Errorf("DBML lacks the ON UPDATE note:\n%s", got)
	}
}
