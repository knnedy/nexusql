//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/db/postgres"
	"github.com/knnedy/nexusql/internal/migrate"
)

const enumTables = `CREATE TABLE tasks (id int PRIMARY KEY, status status NOT NULL DEFAULT 'todo', past status[], size size);
	CREATE VIEW open_tasks AS SELECT id, status FROM tasks WHERE status <> 'done';`

// enumPair is two databases: here with its enums as given, there with status reordered, without
// dropped and with blocked, and size given a first and a middle value; both hold the same tables.
func enumPair(t *testing.T, rows string) (here, there db.Provider) {
	ctx := context.Background()
	for i, enums := range []string{
		`CREATE TYPE status AS ENUM ('todo', 'doing', 'done', 'dropped'); CREATE TYPE size AS ENUM ('s', 'l');`,
		`CREATE TYPE status AS ENUM ('done', 'doing', 'todo', 'blocked'); CREATE TYPE size AS ENUM ('xs', 's', 'm', 'l');`,
	} {
		p, err := postgres.Connect(ctx, dbtest.PostgresDB(t))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		if _, err := dbtest.Script(ctx, p, enums+enumTables, 0); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			here = p
		} else {
			there = p
		}
	}
	if _, err := dbtest.Script(ctx, here, rows, 0); err != nil {
		t.Fatal(err)
	}
	return here, there
}

func matching(t *testing.T, here, there db.Provider) (migrate.Script, string) {
	exp, _ := db.ExporterFor(here.Kind())
	hs, _ := here.IntrospectSchema(context.Background(), "public")
	ts, _ := there.IntrospectSchema(context.Background(), "public")
	s := migrate.Match(hs, ts, here, here.Editing(), exp)
	return s, strings.Join(append(append([]string{"BEGIN;"}, s.Statements...), "COMMIT;"), "\n")
}

func TestMatchRemovesAndReordersEnumValues(t *testing.T) {
	ctx := context.Background()
	here, there := enumPair(t, `INSERT INTO tasks VALUES (1, 'doing', '{todo,doing}', 's'), (2, 'done', '{}', 'l')`)
	s, sql := matching(t, here, there)
	if len(s.Skipped) > 0 || len(s.Deletes) > 0 {
		t.Fatalf("skipped %q, deletes %q\n%s", s.Skipped, s.Deletes, sql)
	}
	for _, want := range []string{`ALTER TYPE "size" ADD VALUE 'xs' BEFORE 's';`, `ALTER TYPE "size" ADD VALUE 'm' AFTER 's';`} {
		if !strings.Contains(sql, want) || strings.Contains(sql, `"size" RENAME`) {
			t.Errorf("values put among the others should be added in place:\n%s", sql)
		}
	}
	if _, err := dbtest.Script(ctx, here, sql, 0); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	hs, _ := here.IntrospectSchema(ctx, "public")
	ts, _ := there.IntrospectSchema(ctx, "public")
	if d := db.Compare(hs, ts); len(d.Tables)+len(d.Views)+len(d.Enums) > 0 {
		t.Fatalf("still differs: %+v\n%s", d, sql)
	}
	res, err := dbtest.Script(ctx, here, "SELECT status::text || ' ' || past::text || ' ' || size::text FROM tasks ORDER BY id", 10)
	if err != nil || fmt.Sprint(res.Rows) != "[[doing {todo,doing} s] [done {} l]]" {
		t.Errorf("rows = %v (%v)", res.Rows, err)
	}
	if _, err := dbtest.Script(ctx, here, "INSERT INTO tasks (id) VALUES (3); SELECT * FROM open_tasks", 0); err != nil {
		t.Errorf("the default or the view broke: %v", err)
	}
}

func TestMatchRefusesARowWithARemovedEnumValue(t *testing.T) {
	ctx := context.Background()
	here, there := enumPair(t, `INSERT INTO tasks VALUES (1, 'dropped', '{}', 's')`)
	_, sql := matching(t, here, there)
	if _, err := dbtest.Script(ctx, here, sql, 0); err == nil {
		t.Fatalf("a row holding a value there hasn't ran:\n%s", sql)
	}
	hs, _ := here.IntrospectSchema(ctx, "public")
	if fmt.Sprint(hs.Enums) != "[{size [s l]} {status [todo doing done dropped]}]" {
		t.Errorf("enums = %+v, want them left as they were", hs.Enums)
	}
}
