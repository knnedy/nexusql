package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
)

// @dbml/core reads a backslash in single quotes as itself but in triple quotes as an escape,
// and only triple quotes hold a newline; checked against @dbml/core 11.1.0.
func TestDBMLStringsKeepBackslashes(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindSQLite)
	if err != nil {
		t.Fatal(err)
	}
	def := `'C:\temp\'`
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "files", PrimaryKey: []string{"id"}, Fields: []db.Field{
		{Name: "id", Type: db.FieldTypeInteger, NativeType: "INTEGER", IsPrimaryKey: true},
		{Name: "dir", Type: db.FieldTypeText, NativeType: "TEXT", Nullable: true, DefaultValue: &def},
		{Name: "plain", Type: db.FieldTypeText, NativeType: "TEXT", Nullable: true, DefaultValue: ptr(`'it''s'`)},
	}}}}, ex)
	got := export.DBML(m)
	for _, want := range []string{`dir TEXT [default: '''C:\\temp\\''']`, `plain TEXT [default: 'it\'s']`} {
		if !strings.Contains(got, want) {
			t.Errorf("DBML lacks %s in:\n%s", want, got)
		}
	}
}

func ptr(s string) *string { return &s }
