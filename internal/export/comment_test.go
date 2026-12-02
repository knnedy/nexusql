package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	_ "github.com/knnedy/nexusql/internal/db/postgres"
	"github.com/knnedy/nexusql/internal/export"
)

// commented is a Postgres table whose email column has a two-line comment that could end a
// block comment.
func commented(t *testing.T) *export.Model {
	t.Helper()
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	return export.Build(&db.Schema{Tables: []db.Table{{Name: "users", Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true},
		{Name: "email", Type: db.FieldTypeText, NativeType: "text", Comment: "Where receipts go.\nNever */ empty."},
	}}}}, ex)
}

// Formats that cannot set a column comment keep it as their own doc comment on the column.
func TestAColumnCommentBecomesTheFormatsDocComment(t *testing.T) {
	m := commented(t)
	for _, c := range []struct{ format, got, want string }{
		{"Prisma", export.Prisma(m), "  id    Int    @id\n  /// Where receipts go.\n  /// Never */ empty.\n  email String\n"},
	} {
		if !strings.Contains(c.got, c.want) {
			t.Errorf("%s lacks\n%s\nin:\n%s", c.format, c.want, c.got)
		}
	}
}
