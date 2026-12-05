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

// Formats that cannot declare triggers keep them, and their functions, as SQL in comments.
func TestFormatsKeepTriggersAsComments(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	m := export.Build(&db.Schema{Tables: []db.Table{{Name: "books", PrimaryKey: []string{"id"},
		Fields: []db.Field{{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true}},
		Triggers: []db.Trigger{{Name: "a", Timing: "BEFORE", Events: []string{"INSERT"},
			SQL:      "CREATE TRIGGER a BEFORE INSERT ON books FOR EACH ROW EXECUTE FUNCTION touch()",
			Function: "CREATE OR REPLACE FUNCTION public.touch()\n RETURNS trigger\nAS $f$ BEGIN RETURN NEW; END $f$"}},
	}}}, ex)
	for _, c := range []struct {
		format, comment, out string
	}{
		{"Prisma", "//", export.Prisma(m)}, {"DBML", "//", export.DBML(m)}, {"Drizzle", "//", export.Drizzle(m)},
		{"TypeORM", "//", export.TypeORM(m)}, {"GORM", "//", export.GORM(m)}, {"SQLAlchemy", "#", export.SQLAlchemy(m)},
	} {
		for _, want := range []string{
			c.comment + " " + c.format + " cannot declare triggers; create them in a migration:",
			c.comment + " CREATE OR REPLACE FUNCTION public.touch()",
			c.comment + "  RETURNS trigger",
			c.comment + " CREATE TRIGGER a BEFORE INSERT ON books FOR EACH ROW EXECUTE FUNCTION touch();",
		} {
			if !strings.Contains(c.out, want) {
				t.Errorf("%s lacks %q in:\n%s", c.format, want, c.out)
				break
			}
		}
	}
}

// A view's triggers come after the view in the SQL export, in its own SQL, and in other formats' notes.
func TestViewTriggersAreKept(t *testing.T) {
	ex, err := db.ExporterFor(db.ProviderKindPostgres)
	if err != nil {
		t.Fatal(err)
	}
	trig := "CREATE TRIGGER add INSTEAD OF INSERT ON shelf FOR EACH ROW EXECUTE FUNCTION add_book()"
	m := export.Build(&db.Schema{
		Tables: []db.Table{{Name: "books", PrimaryKey: []string{"id"}, Fields: []db.Field{{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer", IsPrimaryKey: true}}}},
		Views: []db.View{{Name: "shelf", Definition: " SELECT books.id\n   FROM books", Fields: []db.Field{{Name: "id", Type: db.FieldTypeInteger, NativeType: "integer"}},
			Triggers: []db.Trigger{{Name: "add", Timing: "INSTEAD OF", Events: []string{"INSERT"}, SQL: trig,
				Function: "CREATE OR REPLACE FUNCTION public.add_book()\n RETURNS trigger\nAS $f$ BEGIN RETURN NEW; END $f$"}}}},
	}, ex)
	all := export.SQL(m)
	if v, f, tr := strings.Index(all, `CREATE VIEW "shelf"`), strings.Index(all, "FUNCTION public.add_book()"), strings.Index(all, trig+";"); v < 0 || f < v || tr < f {
		t.Errorf("SQL export lacks the view, then its trigger function, then its trigger:\n%s", all)
	}
	if one, _ := export.TableSQL(m, "shelf"); !strings.HasSuffix(one, trig+";\n") {
		t.Errorf("shelf SQL does not end with its trigger:\n%s", one)
	}
	if p := export.Prisma(m); !strings.Contains(p, "// "+trig+";") {
		t.Errorf("Prisma lacks the view trigger as a comment:\n%s", p)
	}
}
