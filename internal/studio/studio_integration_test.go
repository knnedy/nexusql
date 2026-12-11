//go:build integration

package studio_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	_ "github.com/knnedy/nexusql/internal/db/mysql"
	"github.com/knnedy/nexusql/internal/rowdiff"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestPostgres(t *testing.T) { testDialect(t, dbtest.PostgresDB(t), `SELECT pg_sleep(30)`) }
func TestMySQL(t *testing.T)    { testDialect(t, dbtest.MySQLDB(t), `SELECT SLEEP(30)`) }

// A database whose tables live outside public opens on them; everything follows the chosen
// schema, and only listed schemas can be chosen.
func TestPostgresSchemas(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	uri := dbtest.PostgresDB(t)
	if _, err := s.Connect(ctx, uri, "schemas"); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`CREATE SCHEMA app`,
		`CREATE TABLE app.invoices (id integer PRIMARY KEY, total numeric)`,
		`INSERT INTO app.invoices VALUES (1, 9.5)`,
	} {
		if _, err := s.Query(ctx, sql, true); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	// Reconnect: the choice is made when the connection opens.
	if _, err := s.Connect(ctx, uri, "schemas"); err != nil {
		t.Fatal(err)
	}
	list, err := s.Schemas(ctx)
	if err != nil || list.Active != "app" || len(list.Schemas) != 2 {
		t.Fatalf("Schemas = %+v (err %v), want public and app, app active since public is empty", list, err)
	}
	sch, err := s.Schema(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("invoices"); !ok {
		t.Fatalf("active schema tables %+v, want invoices", sch.Tables)
	}
	if page, err := s.Rows(ctx, studio.RowsQuery{Table: "invoices", Limit: 10}); err != nil || len(page.Rows) != 1 {
		t.Fatalf("rows: %+v (err %v)", page.Rows, err)
	}
	if _, err := s.Query(ctx, `SELECT COUNT(*) FROM invoices`, false); err != nil {
		t.Fatalf("console in app: %v", err)
	}

	if _, err := s.Query(ctx, `CREATE TABLE public.items (id integer PRIMARY KEY)`, true); err != nil {
		t.Fatal(err)
	}
	if list, err = s.Schemas(ctx); err != nil || list.Active != "app" { // a write keeps the choice
		t.Fatalf("after console DDL: %+v (err %v), want app still active", list, err)
	}
	if err := s.SetSchema(ctx, "public"); err != nil {
		t.Fatal(err)
	}
	if sch, err = s.Schema(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("items"); !ok || len(sch.Tables) != 1 {
		t.Fatalf("after switching to public: %+v, want items alone", sch.Tables)
	}
	if _, err := s.Rows(ctx, studio.RowsQuery{Table: "invoices", Limit: 10}); err == nil {
		t.Fatal("invoices still browsable from public")
	}
	for _, bad := range []string{"nope", "pg_catalog", "information_schema", ""} {
		if err := s.SetSchema(ctx, bad); err == nil {
			t.Errorf("SetSchema(%q) accepted", bad)
		}
	}

	// With tables in public, a new connection opens there.
	if _, err := s.Connect(ctx, uri, "schemas"); err != nil {
		t.Fatal(err)
	}
	if list, err = s.Schemas(ctx); err != nil || list.Active != "public" {
		t.Fatalf("Schemas = %+v (err %v), want public active", list, err)
	}
}

// Edit table changes existing columns in place, after renames, keeping their values; MySQL
// restates the whole column, so what the form doesn't touch (a comment) stays.
func TestColumnChanges(t *testing.T) {
	for name, open := range map[string]func(*testing.T) string{"postgres": dbtest.PostgresDB, "mysql": dbtest.MySQLDB} {
		t.Run(name, func(t *testing.T) {
			s := newService(t)
			ctx := context.Background()
			if _, err := s.Connect(ctx, open(t), "changes"); err != nil {
				t.Fatal(err)
			}
			setup := []string{
				`CREATE TABLE authors (id integer PRIMARY KEY)`,
				`CREATE TABLE publishers (id integer PRIMARY KEY)`,
				`CREATE TABLE books (id integer PRIMARY KEY, price integer, pages integer, author_id integer, publisher_id integer, isbn varchar(20) UNIQUE, FOREIGN KEY (author_id) REFERENCES authors (id), FOREIGN KEY (publisher_id) REFERENCES publishers (id))`,
				`INSERT INTO authors VALUES (1)`,
				`INSERT INTO publishers VALUES (1)`,
				`INSERT INTO books VALUES (1, 250, 12, 1, 1, 'x')`,
			}
			if name == "mysql" {
				setup = append(setup, `ALTER TABLE books ADD COLUMN note varchar(40) COMMENT 'kept'`)
			}
			for _, sql := range setup {
				if _, err := s.Query(ctx, sql, true); err != nil {
					t.Fatalf("%s: %v", sql, err)
				}
			}
			before, err := s.Schema(ctx, "")
			if err != nil {
				t.Fatal(err)
			}
			table, _ := before.Table("books")
			if len(table.UniqueKeys) != 1 {
				t.Fatalf("unique keys %+v, want isbn's", table.UniqueKeys)
			}
			yes := true
			spec := studio.ChangeSpec{
				DropIndexes: []string{table.UniqueKeys[0].Name},
				Renames:     []studio.RenameSpec{{From: "pages", To: "page_count"}},
				Changes: []studio.ColumnChangeSpec{
					{Column: "price", Kind: "decimal", Default: &studio.DefaultSpec{Kind: "value", Value: "0"}},
					{Column: "pages", Required: &yes},
					{Column: "publisher_id", Reference: &studio.RefSpec{Table: "publishers", Column: "id", OnDelete: "SET NULL"}},
					{Column: "author_id", DropReference: true},
				},
			}
			if name == "mysql" {
				spec.Changes = append(spec.Changes, studio.ColumnChangeSpec{Column: "note", Required: &yes})
				if _, err := s.Query(ctx, `UPDATE books SET note = 'n'`, true); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.AlterTable(ctx, "books", spec, true); err != nil {
				t.Fatal(err)
			}
			sch, err := s.Schema(ctx, "")
			if err != nil {
				t.Fatal(err)
			}
			books, _ := sch.Table("books")
			if len(books.UniqueKeys) != 0 {
				t.Errorf("isbn is still unique: %+v", books.UniqueKeys)
			}
			col := func(n string) db.Field {
				for _, f := range books.Fields {
					if f.Name == n {
						return f
					}
				}
				t.Fatalf("no column %s in %+v", n, books.Fields)
				return db.Field{}
			}
			if f := col("price"); f.Type != db.FieldTypeNumeric || f.DefaultValue == nil || !strings.Contains(*f.DefaultValue, "0") {
				t.Errorf("price = %s default %v, want a decimal defaulting to 0", f.NativeType, f.DefaultValue)
			}
			if col("page_count").Nullable {
				t.Error("page_count is still nullable")
			}
			if name == "mysql" {
				if f := col("note"); f.Nullable || f.Comment != "kept" {
					t.Errorf("note = nullable %v, comment %q; want required and its comment kept", f.Nullable, f.Comment)
				}
			}
			var refs []string
			for _, r := range sch.Relations {
				if r.SourceTable == "books" {
					refs = append(refs, r.SourceField+">"+r.TargetTable+" "+string(r.OnDelete))
				}
			}
			if !slices.Equal(refs, []string{"publisher_id>publishers SET NULL"}) {
				t.Errorf("references %q, want only publisher_id, set null", refs)
			}
			page, err := s.Rows(ctx, studio.RowsQuery{Table: "books", Limit: 1})
			if err != nil || len(page.Rows) != 1 || !strings.HasPrefix(fmt.Sprint(page.Rows[0]["price"]), "250") {
				t.Errorf("rows %+v (err %v), want price 250 kept", page.Rows, err)
			}
		})
	}
}

// SQL to match runs in the schema shown, and only between databases of one kind.
func TestMatchWithPostgres(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	other, err := s.Connect(ctx, dbtest.PostgresDB(t), "other")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE loans (id integer PRIMARY KEY, due date)`)
	uri := dbtest.PostgresDB(t)
	if _, err := s.Connect(ctx, uri, "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE SCHEMA app`, `CREATE TABLE app.invoices (id integer PRIMARY KEY)`)
	if _, err := s.Connect(ctx, uri, "here"); err != nil { // opens on app, as public is empty
		t.Fatal(err)
	}
	m, err := s.MatchWith(ctx, other.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.MatchWith(ctx, other.ProjectID, "", true, m.SQL); err != nil {
		t.Fatal(err)
	}
	if got, err := s.CompareWith(ctx, other.ProjectID, ""); err != nil || len(got.Diff.Tables) > 0 {
		t.Fatalf("after matching: %+v, %v", got.Diff.Tables, err)
	}
	if res, err := s.Query(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'`, true); err != nil || fmt.Sprint(res.Rows[0][0]) != "0" {
		t.Fatalf("tables made in public: %v, %v", res, err)
	}

	if _, err := s.Connect(ctx, sqliteURI(t), "lite"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MatchWith(ctx, other.ProjectID, "", false, ""); !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "same kind") {
		t.Fatalf("across kinds: %v", err)
	}
}

func TestSnapshotOfOneSchemaPostgres(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	p, err := s.Connect(ctx, dbtest.PostgresDB(t), "here")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE books (id integer PRIMARY KEY)`, `CREATE SCHEMA app`, `CREATE TABLE app.invoices (id integer PRIMARY KEY)`)
	snap, err := s.TakeSnapshot(ctx, p.ProjectID, "public only")
	if err != nil || snap.Schema != "public" || snap.Tables != 1 {
		t.Fatalf("snapshot = %+v, %v", snap, err)
	}
	if err := s.SetSchema(ctx, "app"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompareSnapshot(ctx, p.ProjectID, snap.ID); !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "switch to public") {
		t.Fatalf("compare from app = %v, want it to name the schema", err)
	}
	if err := s.SetSchema(ctx, "public"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.CompareSnapshot(ctx, p.ProjectID, snap.ID); err != nil || len(got.Diff.Tables) > 0 {
		t.Fatalf("compare on public = %+v, %v", got.Diff, err)
	}
}

func TestMigrationRoundTripPostgres(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	p, err := s.Connect(ctx, dbtest.PostgresDB(t), "here")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TYPE mood AS ENUM ('sad', 'ok', 'happy')`,
		`CREATE TABLE books (id integer PRIMARY KEY, title text NOT NULL, price numeric, mood mood, pages integer GENERATED ALWAYS AS (1) STORED)`,
		`CREATE TABLE loans (id integer PRIMARY KEY, book_id integer REFERENCES books (id))`)
	before, err := s.TakeSnapshot(ctx, p.ProjectID, "before")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `ALTER TABLE loans DROP CONSTRAINT loans_book_id_fkey`, `ALTER TABLE books DROP COLUMN mood`, `DROP TYPE mood`,
		`CREATE TYPE mood AS ENUM ('ok', 'great')`, `ALTER TABLE books ADD COLUMN mood mood`,
		`ALTER TABLE books ALTER COLUMN title TYPE varchar(200)`, `ALTER TABLE books DROP COLUMN pages`,
		`ALTER TABLE books ADD COLUMN pages integer GENERATED ALWAYS AS (2) STORED`, `CREATE TABLE reviews (id integer PRIMARY KEY)`)
	after, err := s.TakeSnapshot(ctx, p.ProjectID, "after")
	if err != nil {
		t.Fatal(err)
	}
	mig, err := s.MigrationSnapshot(ctx, p.ProjectID, before.ID)
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, mig.Up.SQL)
	if got, err := s.CompareSnapshot(ctx, p.ProjectID, before.ID); err != nil || len(got.Diff.Tables)+len(got.Diff.Enums) > 0 {
		t.Fatalf("after up: %+v, %v\n%s", got.Diff, err, mig.Up.SQL)
	}
	run(t, s, mig.Down.SQL)
	if got, err := s.CompareSnapshot(ctx, p.ProjectID, after.ID); err != nil || len(got.Diff.Tables)+len(got.Diff.Enums) > 0 {
		t.Fatalf("after down: %+v, %v\n%s", got.Diff, err, mig.Down.SQL)
	}
}

func TestMatchPartlyRunMySQL(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	other, err := s.Connect(ctx, dbtest.MySQLDB(t), "other")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE books (id int PRIMARY KEY, title int)`, `CREATE TABLE authors (id int PRIMARY KEY)`)
	if _, err := s.Connect(ctx, dbtest.MySQLDB(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE books (id int PRIMARY KEY, title varchar(20))`, `INSERT INTO books VALUES (1, 'not a number')`)
	m, err := s.MatchWith(ctx, other.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	// MySQL commits each statement: authors is made, then title can't turn int
	if _, err := s.MatchWith(ctx, other.ProjectID, "", true, m.SQL); err == nil || !strings.Contains(err.Error(), "1 of 2 changes ran, then:") {
		t.Fatalf("partly run = %v\n%s", err, m.SQL)
	}
}

func TestMySQLOpensOnItsOwnDatabase(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	shopURI := dbtest.MySQLDB(t)
	shop, err := s.Connect(ctx, shopURI, "shop")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE orders (id int PRIMARY KEY)`)
	newURI := dbtest.MySQLDB(t)
	newName := newURI[strings.LastIndex(newURI, "/")+1:]
	fresh, err := s.Connect(ctx, newURI, "new")
	if err != nil {
		t.Fatal(err)
	}
	if list, err := s.Schemas(ctx); err != nil || list.Active != newName {
		t.Fatalf("an empty database the URI names opens on %q (%v), want %q", list.Active, err, newName)
	}
	run(t, s, `CREATE TABLE users (id int PRIMARY KEY)`)
	r, err := s.Query(ctx, `SELECT TABLE_SCHEMA FROM information_schema.TABLES WHERE TABLE_NAME = 'users' AND TABLE_SCHEMA <> 'performance_schema'`, false)
	if err != nil || len(r.Rows) != 1 || r.Rows[0][0] != newName {
		t.Fatalf("console CREATE TABLE landed in %v (%v), want %s", r.Rows, err, newName)
	}
	run(t, s, `DROP TABLE users`)

	// compared from shop, the empty project is read as its own database too
	if _, err := s.Connect(ctx, shopURI, "shop"); err != nil {
		t.Fatal(err)
	}
	cmp, err := s.CompareWith(ctx, fresh.ProjectID, "")
	if err != nil || cmp.Schema != newName {
		t.Fatalf("compare reads %q (%v), want %q", cmp.Schema, err, newName)
	}
	if list, err := s.Schemas(ctx); err != nil || list.Active == newName {
		t.Fatalf("shop opens on %q (%v)", list.Active, err)
	}
	_ = shop
}

// Measuring runs the statement, so the studio takes reads only; the plan names the shown
// schema's tables.
func TestExplainMeasuredPostgres(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	if _, err := s.Connect(ctx, dbtest.PostgresDB(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE books (id integer PRIMARY KEY, title text)`, `INSERT INTO books VALUES (1, 'a'), (2, 'b')`)
	res, err := s.Explain(ctx, studio.ExplainQuery{SQL: `SELECT title FROM books WHERE title = 'a'`, Measure: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Measured || !res.CanMeasure || res.Steps[0].Table != "books" || res.Steps[0].Actual == nil || *res.Steps[0].Actual != 1 {
		t.Errorf("plan %+v", res)
	}
	if _, err := s.Explain(ctx, studio.ExplainQuery{SQL: `UPDATE books SET title = 'x'`, Measure: true}); !errors.Is(err, studio.ErrInvalid) ||
		!strings.Contains(err.Error(), "only statements that read") {
		t.Errorf("measured an update: %v", err)
	}
	if res, err := s.Explain(ctx, studio.ExplainQuery{SQL: `UPDATE books SET title = 'x'`}); err != nil || res.Measured {
		t.Errorf("explaining an update: %+v %v", res, err)
	}
}

// The same rows read from two databases compare equal whatever types the driver hands back;
// one changed value is the only difference.
func compareRowsTyped(t *testing.T, uri func(*testing.T) string, create, insert, change string) {
	ctx := context.Background()
	s := newService(t)
	there, err := s.Connect(ctx, uri(t), "there")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, create, insert)
	if _, err := s.Connect(ctx, uri(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, create, insert, change)
	got, err := s.CompareRowsWith(ctx, there.ProjectID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tables) != 1 {
		t.Fatalf("%+v", got.Tables)
	}
	tb := got.Tables[0]
	if tb.LeftOut != "" || tb.Counts.Changed != 1 || tb.Counts.OnlyHere+tb.Counts.OnlyThere != 0 {
		t.Fatalf("%+v", tb)
	}
	if d := tb.Changed[0].Differs; len(d) != 1 || d[0] != "note" {
		t.Errorf("differs %v, want [note]: %+v", d, tb.Changed[0])
	}
	// The other side's rows, written as SQL here, leave nothing to tell apart.
	run(t, s, `DELETE FROM kinds`)
	m, err := s.MatchRowsWith(ctx, there.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.MatchRowsWith(ctx, there.ProjectID, "", true, m.SQL); err != nil {
		t.Fatalf("%v\n%s", err, m.SQL)
	}
	if got, err = s.CompareRowsWith(ctx, there.ProjectID, ""); err != nil || got.Tables[0].Counts != (rowdiff.Counts{}) {
		t.Errorf("after matching: %+v %v\n%s", got.Tables[0], err, m.SQL)
	}
}

func TestCompareRowsTypedPostgres(t *testing.T) {
	compareRowsTyped(t, dbtest.PostgresDB,
		`CREATE TABLE kinds (id uuid PRIMARY KEY, price numeric(10,2), ratio double precision, at timestamptz, day date, doc jsonb, raw bytea, tags text[], ok boolean, note text)`,
		`INSERT INTO kinds VALUES ('7b0e3c1a-2f4d-4a7e-9a51-3c2b1d0e9f88', 10.50, 0.1, '2026-12-12 10:00:00+03', '2026-12-12', '{"b": 1, "a": [1, 2]}', '\xdeadbeef', '{x,y}', true, 'same'),
			('0b0e3c1a-2f4d-4a7e-9a51-3c2b1d0e9f88', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'same')`,
		`UPDATE kinds SET note = 'changed' WHERE price IS NULL`)
}

func TestCompareRowsTypedMySQL(t *testing.T) {
	compareRowsTyped(t, dbtest.MySQLDB,
		`CREATE TABLE kinds (id BINARY(16) PRIMARY KEY, price DECIMAL(10,2), ratio DOUBLE, at DATETIME(3), day DATE, doc JSON, raw BLOB, ok BOOLEAN, note VARCHAR(20))`,
		`INSERT INTO kinds VALUES (UNHEX('7B0E3C1A2F4D4A7E9A513C2B1D0E9F88'), 10.50, 0.1, '2026-12-12 10:00:00.250', '2026-12-12', '{"b": 1, "a": [1, 2]}', X'DEADBEEF', TRUE, 'same'),
			(UNHEX('0B0E3C1A2F4D4A7E9A513C2B1D0E9F88'), NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'same')`,
		`UPDATE kinds SET note = 'changed' WHERE price IS NULL`)
}

// Rows written with their identity keep it, and the counter moves past them.
func TestMatchRowsIdentityPostgres(t *testing.T) {
	ctx := context.Background()
	s := newService(t)
	create := `CREATE TABLE pets (id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name text)`
	there, err := s.Connect(ctx, dbtest.PostgresDB(t), "there")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, create, `INSERT INTO pets (name) VALUES ('Rex'), ('Tom'), ('Kit')`)
	if _, err := s.Connect(ctx, dbtest.PostgresDB(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, create, `INSERT INTO pets (name) VALUES ('Rex'), ('Tom')`)
	m, err := s.MatchRowsWith(ctx, there.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.SQL, `OVERRIDING SYSTEM VALUE VALUES`) {
		t.Errorf("SQL:\n%s", m.SQL)
	}
	if _, err := s.MatchRowsWith(ctx, there.ProjectID, "", true, m.SQL); err != nil {
		t.Fatal(err)
	}
	run(t, s, `INSERT INTO pets (name) VALUES ('Ivy')`)
	res, err := s.Query(ctx, `SELECT id FROM pets WHERE name = 'Ivy'`, false)
	if err != nil || fmt.Sprint(res.Rows) != "[[4]]" {
		t.Errorf("the next pet: %v %v", res.Rows, err)
	}
}
