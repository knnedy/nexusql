package export_test

import (
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	_ "github.com/knnedy/nexusql/internal/db/postgres"
	"github.com/knnedy/nexusql/internal/export"
)

// A table's own SQL ends with its triggers, each function once, before the first that runs it.
func TestTableSQLEndsWithTriggers(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	fn := "CREATE OR REPLACE FUNCTION public.touch()\n RETURNS trigger\n LANGUAGE plpgsql\nAS $function$ BEGIN RETURN NEW; END $function$\n"
	schema := &db.Schema{Tables: []db.Table{
		{Name: "books", Fields: []db.Field{{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer"}}, Triggers: []db.Trigger{
			{Name: "a", Timing: "BEFORE", Events: []string{"INSERT"}, SQL: "CREATE TRIGGER a BEFORE INSERT ON books FOR EACH ROW EXECUTE FUNCTION touch()", Function: fn},
			{Name: "b", Timing: "BEFORE", Events: []string{"UPDATE"}, SQL: "CREATE TRIGGER b BEFORE UPDATE ON books FOR EACH ROW EXECUTE FUNCTION touch()", Function: fn},
		}},
		{Name: "authors", Fields: []db.Field{{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer"}}},
	}}
	got, ok := export.TableSQL(export.Build(schema, ex), "books")
	if !ok {
		t.Fatal("books not rendered")
	}
	f, a, b := strings.Index(got, "FUNCTION public.touch()"), strings.Index(got, "CREATE TRIGGER a "), strings.Index(got, "CREATE TRIGGER b ")
	if strings.Count(got, "FUNCTION public.touch()") != 1 || f < 0 || a < f || b < a || !strings.Contains(got, "$function$;") || !strings.HasSuffix(got, "touch();\n") {
		t.Fatalf("books SQL:\n%s", got)
	}
	if other, _ := export.TableSQL(export.Build(schema, ex), "authors"); strings.Contains(other, "TRIGGER") {
		t.Fatalf("authors SQL has another table's triggers:\n%s", other)
	}
}
