package dbtest

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
	"github.com/knnedy/nexusql/internal/migrate"
)

// testMatch runs the script that makes one database match another, then compares them again.
func testMatch(t *testing.T, h Harness) {
	read := func(t *testing.T, p db.Provider) *db.Schema {
		t.Helper()
		s, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	match := func(t *testing.T, here, there db.Provider) migrate.Script {
		t.Helper()
		exp, err := db.ExporterFor(here.Kind())
		if err != nil {
			t.Fatal(err)
		}
		s := migrate.Match(read(t, here), read(t, there), here, here.Editing(), exp)
		if len(s.Statements) > 0 {
			mustExec(t, here, scriptSQL(s))
		}
		return s
	}
	same := func(t *testing.T, here, there db.Provider) {
		t.Helper()
		if d := db.Compare(read(t, here), read(t, there)); len(d.Tables)+len(d.Views)+len(d.Enums) > 0 {
			b, _ := json.MarshalIndent(d, "", "  ")
			t.Fatalf("still differs:\n%s", b)
		}
	}
	exec := func(t *testing.T, p db.Provider, stmts ...string) {
		t.Helper()
		for _, s := range stmts {
			mustExec(t, p, s)
		}
	}
	fresh := func(t *testing.T, stmts []string) db.Provider {
		p := h.Open(t)
		exec(t, p, stmts...)
		return p
	}

	if h.Export.Setup != nil {
		t.Run("creates everything only the other has", func(t *testing.T) {
			here, there := h.Open(t), fresh(t, h.Export.Setup)
			s := match(t, here, there)
			if len(s.Skipped) > 0 || len(s.Deletes) > 0 {
				t.Fatalf("skipped %q, deletes %q", s.Skipped, s.Deletes)
			}
			same(t, here, there)
		})
		t.Run("deletes everything only this one has", func(t *testing.T) {
			here, there := fresh(t, h.Export.Setup), h.Open(t)
			s := match(t, here, there)
			if len(s.Skipped) > 0 || len(s.Deletes) == 0 {
				t.Fatalf("skipped %q, deletes %q", s.Skipped, s.Deletes)
			}
			same(t, here, there)
		})
	}

	t.Run("changes the tables both have", func(t *testing.T) {
		here, there := setup(t, h), setup(t, h)
		d := here.Editing()
		users, posts := tableOf(t, there, "users"), tableOf(t, there, "posts")
		home := db.Table{Name: "tags", Schema: users.Schema}
		tags, err := db.CreateTableSQL(there, d, home, []db.NewColumn{
			{Name: "id", Kind: db.KindAutoNumber, Key: db.KeyPrimary},
			{Name: "label", Kind: db.KindShortText, Required: true, Key: db.KeyUnique},
			{Name: "post_id", References: &db.Reference{Table: posts, Field: fieldOf(t, posts, "id"), OnDelete: db.Cascade}},
		})
		if err != nil {
			t.Fatal(err)
		}
		bio, err := db.AddColumnSQL(there, d, users, db.NewColumn{Name: "bio", Kind: db.KindText})
		if err != nil {
			t.Fatal(err)
		}
		exec(t, there, tags, bio, db.DropColumnSQL(there, users, "name"), db.CreateIndexSQL(there, posts, "posts_title", []string{"title"}, false))
		drafts, err := db.CreateTableSQL(here, d, db.Table{Name: "drafts", Schema: tableOf(t, here, "users").Schema}, []db.NewColumn{{Name: "id", Kind: db.KindAutoNumber, Key: db.KeyPrimary}})
		if err != nil {
			t.Fatal(err)
		}
		hereUsers := tableOf(t, here, "users")
		exec(t, here, drafts)
		hereDrafts := tableOf(t, here, "drafts")
		edits, err := db.CreateTableSQL(here, d, db.Table{Name: "edits", Schema: hereUsers.Schema}, []db.NewColumn{ // after drafts, which it points to
			{Name: "id", Kind: db.KindAutoNumber, Key: db.KeyPrimary},
			{Name: "draft_id", References: &db.Reference{Table: hereDrafts, Field: fieldOf(t, hereDrafts, "id")}},
		})
		if err != nil {
			t.Fatal(err)
		}
		exec(t, here, edits, db.CreateIndexSQL(here, hereUsers, "users_email", []string{"email"}, true),
			db.CreateIndexSQL(here, hereUsers, "users_name", []string{"name"}, false), "CREATE VIEW titles AS SELECT title FROM posts")
		exec(t, there, db.CreateIndexSQL(there, posts, "posts_user_title", []string{"user_id", "title"}, true))
		for i, p := range []db.Provider{here, there} { // a UNIQUE written into the table, only there
			sql, err := db.CreateTableSQL(p, d, db.Table{Name: "codes", Schema: tableOf(t, p, "users").Schema}, []db.NewColumn{
				{Name: "id", Kind: db.KindAutoNumber, Key: db.KeyPrimary},
				{Name: "code", Kind: db.KindShortText, Key: map[bool]db.ColumnKey{true: db.KeyUnique}[i == 1]},
			})
			if err != nil {
				t.Fatal(err)
			}
			exec(t, p, sql)
		}
		if d.Change.Columns {
			rel := slices.IndexFunc(read(t, there).Relations, func(r db.Relation) bool { return r.SourceTable == "posts" })
			exec(t, there, db.DropForeignKeySQL(there, d, posts, read(t, there).Relations[rel]),
				db.AddForeignKeySQL(there, posts, "user_id", &db.Reference{Table: users, Field: fieldOf(t, users, "id"), OnDelete: db.Cascade}))
			required := false
			exp, err := db.ExporterFor(there.Kind())
			if err != nil {
				t.Fatal(err)
			}
			m := export.Build(read(t, there), exp)
			whole := func(f db.Field) string { return export.ColumnSQL(m, f) }
			email, err := db.ChangeColumnSQL(there, d, users, db.ColumnChange{Field: fieldOf(t, users, "email"), Required: &required}, whole)
			if err != nil {
				t.Fatal(err)
			}
			exec(t, there, email...)
			short, untitled := db.KindShortText, value("untitled")
			title, err := db.ChangeColumnSQL(there, d, posts, db.ColumnChange{Field: fieldOf(t, posts, "title"), Kind: &short, Default: &untitled}, whole)
			if err != nil {
				t.Fatal(err)
			}
			exec(t, there, title...)
			for i, p := range []db.Provider{here, there} { // a default that can't convert with the type
				c := db.NewColumn{Name: "active", Kind: db.KindInteger, Default: value("0")}
				if i == 1 {
					c = db.NewColumn{Name: "active", Kind: db.KindBoolean, Default: value("false")}
				}
				sql, err := db.AddColumnSQL(p, d, tableOf(t, p, "users"), c)
				if err != nil {
					t.Fatal(err)
				}
				exec(t, p, sql)
			}
		}
		exec(t, there, "CREATE VIEW titles AS SELECT id, title FROM posts")
		for _, p := range []db.Provider{here, there} { // the same on both sides, over what changes
			exec(t, p, "CREATE VIEW short_titles AS SELECT title FROM titles", "CREATE VIEW shorter AS SELECT title FROM short_titles",
				"CREATE VIEW post_titles AS SELECT title FROM posts")
		}
		s := match(t, here, there)
		if len(s.Skipped) > 0 {
			t.Fatalf("skipped %q", s.Skipped)
		}
		if want := []string{"drafts", "edits", "users.name"}; !slices.Equal(s.Deletes, want) {
			t.Fatalf("deletes %q, want %q", s.Deletes, want)
		}
		same(t, here, there)
	})
}

const migrations = "schema_migrations: a migration tool's own table, left as it is"

// testMatchLimits checks a change of a column and its reference is written, and a migration
// tool's own table is named and left.
func testMatchLimits(t *testing.T, h Harness) {
	here, there := h.Open(t), h.Open(t)
	d := here.Editing()
	mustExec(t, here, "CREATE TABLE schema_migrations (version VARCHAR(20) PRIMARY KEY)")
	for i, p := range []db.Provider{here, there} {
		people, err := db.CreateTableSQL(p, d, db.Table{Name: "people"}, []db.NewColumn{{Name: "id", Kind: db.KindAutoNumber, Key: db.KeyPrimary}})
		if err != nil {
			t.Fatal(err)
		}
		mustExec(t, p, people)
		ppl := tableOf(t, p, "people")
		ref := &db.Reference{Table: ppl, Field: fieldOf(t, ppl, "id")}
		if i == 1 {
			ref.OnDelete = db.Cascade
		}
		sql, err := db.CreateTableSQL(p, d, db.Table{Name: "notes", Schema: ppl.Schema}, []db.NewColumn{
			{Name: "id", Kind: db.KindAutoNumber, Key: db.KeyPrimary},
			{Name: "body", Kind: db.KindText, Required: i == 1, Default: value(map[bool]string{true: "none"}[i == 1])},
			{Name: "person_id", References: ref},
		})
		if err != nil {
			t.Fatal(err)
		}
		mustExec(t, p, sql)
	}
	exp, err := db.ExporterFor(here.Kind())
	if err != nil {
		t.Fatal(err)
	}
	hs, _ := here.IntrospectSchema(context.Background(), here.DefaultSchema())
	ts, _ := there.IntrospectSchema(context.Background(), there.DefaultSchema())
	s := migrate.Match(hs, ts, here, d, exp)
	if !slices.Equal(s.Skipped, []string{migrations}) || len(s.Statements) == 0 {
		t.Fatalf("statements %q, skipped %q", s.Statements, s.Skipped)
	}
}

// testRebuild matches what only a new copy of a table can change, where the dialect rebuilds:
// rows, the tables pointing to it, its indexes, triggers and views all come through.
func testRebuild(t *testing.T, h Harness) {
	here, there := h.Open(t), h.Open(t)
	if here.Editing().Rebuild == nil {
		t.Skip("changes tables in place")
	}
	base := []string{
		"CREATE TABLE authors (id INTEGER PRIMARY KEY, name TEXT)",
		"CREATE TABLE loans (id INTEGER PRIMARY KEY, book_id INTEGER NOT NULL REFERENCES books (id) ON DELETE CASCADE)",
		"CREATE INDEX books_title ON books (title)",
		"CREATE VIEW cheap AS SELECT title FROM books WHERE price < 10",
		"CREATE VIEW tag_codes AS SELECT code FROM tags", // over a table only its key changes in
	}
	mustExec(t, here, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT, price INTEGER, author_id INTEGER REFERENCES authors (id),
		shout TEXT GENERATED ALWAYS AS (upper(title)) VIRTUAL, legacy TEXT)`)
	mustExec(t, there, `CREATE TABLE books (id INTEGER PRIMARY KEY, title VARCHAR(200) NOT NULL DEFAULT 'untitled', price INTEGER CHECK (price >= 0),
		author_id INTEGER REFERENCES authors (id) ON DELETE SET NULL, shout TEXT GENERATED ALWAYS AS (upper(title)) VIRTUAL)`)
	mustExec(t, here, "CREATE TABLE tags (code TEXT, label TEXT, PRIMARY KEY (code))")
	mustExec(t, there, "CREATE TABLE tags (code TEXT, label TEXT, PRIMARY KEY (code, label))")
	for _, p := range []db.Provider{here, there} {
		for _, s := range base {
			mustExec(t, p, s)
		}
	}
	for _, s := range []string{
		"CREATE TRIGGER books_touch AFTER UPDATE ON books BEGIN UPDATE authors SET name = name WHERE id = NEW.author_id; END",
		"INSERT INTO authors (id, name) VALUES (1, 'Ada')",
		"INSERT INTO books (id, title, price, author_id) VALUES (1, 'Notes', 5, 1), (2, 'Engines', 12, 1)",
		"INSERT INTO loans (id, book_id) VALUES (1, 1), (2, 2), (3, 2)",
		"INSERT INTO tags VALUES ('a', 'x')",
	} {
		mustExec(t, here, s)
	}
	read := func(p db.Provider) *db.Schema {
		s, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	exp, err := db.ExporterFor(here.Kind())
	if err != nil {
		t.Fatal(err)
	}
	s := migrate.Match(read(here), read(there), here, here.Editing(), exp)
	if len(s.Skipped) > 0 || !slices.Equal(s.Deletes, []string{"books.legacy"}) {
		t.Fatalf("skipped %q, deletes %q", s.Skipped, s.Deletes)
	}
	mustExec(t, here, scriptSQL(s))
	if d := db.Compare(read(here), read(there)); len(d.Tables)+len(d.Views) > 0 {
		b, _ := json.MarshalIndent(d, "", "  ")
		t.Fatalf("still differs:\n%s", b)
	}
	for q, want := range map[string]string{
		"SELECT count(*) FROM loans":                                    "3",
		"SELECT title || price FROM books WHERE id = 2":                 "Engines12",
		"SELECT count(*) FROM cheap":                                    "1",
		"SELECT count(*) FROM tags":                                     "1",
		"SELECT count(*) FROM sqlite_master WHERE name = 'books_touch'": "1",
	} {
		res, err := Script(context.Background(), here, q, 0)
		if err != nil || len(res.Rows) != 1 || str(res.Rows[0][0]) != want {
			t.Errorf("%s = %v (%v), want %s", q, res.Rows, err, want)
		}
	}
	if _, err := Script(context.Background(), here, "INSERT INTO loans (id, book_id) VALUES (9, 99)", 0); err == nil {
		t.Error("loans still has to point to a book")
	}
}

// testRebuildRefused checks rows that no longer fit leave the table as it was.
func testRebuildRefused(t *testing.T, h Harness) {
	here, there := h.Open(t), h.Open(t)
	if here.Editing().Rebuild == nil {
		t.Skip("changes tables in place")
	}
	mustExec(t, here, "CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT)")
	mustExec(t, here, "INSERT INTO books (id, title) VALUES (1, NULL)")
	mustExec(t, there, "CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL)")
	hs, _ := here.IntrospectSchema(context.Background(), here.DefaultSchema())
	ts, _ := there.IntrospectSchema(context.Background(), there.DefaultSchema())
	exp, _ := db.ExporterFor(here.Kind())
	s := migrate.Match(hs, ts, here, here.Editing(), exp)
	_, err := Script(context.Background(), here, scriptSQL(s), 0)
	if err == nil {
		t.Fatal("a NULL title was copied into a required column")
	}
	if d := db.Compare(read2(t, here), hs); len(d.Tables) > 0 {
		t.Fatalf("the table changed: %+v", d.Tables)
	}
}

// testRebuildBrokenKey checks a new reference refuses rows that point to no row.
func testRebuildBrokenKey(t *testing.T, h Harness) {
	here, there := h.Open(t), h.Open(t)
	if here.Editing().Rebuild == nil {
		t.Skip("changes tables in place")
	}
	for _, p := range []db.Provider{here, there} {
		mustExec(t, p, "CREATE TABLE authors (id INTEGER PRIMARY KEY)")
	}
	mustExec(t, here, "CREATE TABLE books (id INTEGER PRIMARY KEY, author_id INTEGER)")
	mustExec(t, here, "INSERT INTO books (id, author_id) VALUES (1, 99)")
	mustExec(t, there, "CREATE TABLE books (id INTEGER PRIMARY KEY, author_id INTEGER REFERENCES authors (id))")
	hs := read2(t, here)
	exp, _ := db.ExporterFor(here.Kind())
	s := migrate.Match(hs, read2(t, there), here, here.Editing(), exp)
	if _, err := Script(context.Background(), here, scriptSQL(s), 0); err == nil {
		t.Fatal("a book pointing to no author was kept under a new reference")
	}
	if d := db.Compare(read2(t, here), hs); len(d.Tables) > 0 {
		t.Fatalf("the table changed: %+v", d.Tables)
	}
}

func read2(t *testing.T, p db.Provider) *db.Schema {
	t.Helper()
	s, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// scriptSQL is s as the studio runs it: its statements in one transaction, Before and After round it.
func scriptSQL(s migrate.Script) string {
	return strings.Join(slices.Concat(s.Before, []string{"BEGIN;"}, s.Statements, []string{"COMMIT;"}, s.After), "\n")
}

// testMatchKeys checks the SQL to match changes checks and moves a primary key, keeping a
// reference into the table that both sides have.
func testMatchKeys(t *testing.T, h Harness) {
	here, there := h.Open(t), h.Open(t)
	mustExec(t, here, `CREATE TABLE authors (id INTEGER NOT NULL, code VARCHAR(10) NOT NULL, PRIMARY KEY (id), UNIQUE (code))`)
	mustExec(t, there, `CREATE TABLE authors (id INTEGER NOT NULL, code VARCHAR(10) NOT NULL, PRIMARY KEY (code), UNIQUE (id))`)
	mustExec(t, here, `CREATE TABLE editions (book INTEGER NOT NULL, lang VARCHAR(5) NOT NULL, price INTEGER,
		CONSTRAINT price_positive CHECK (price > 0), CONSTRAINT price_cap CHECK (price < 1000), PRIMARY KEY (book))`)
	mustExec(t, there, `CREATE TABLE editions (book INTEGER NOT NULL, lang VARCHAR(5) NOT NULL, price INTEGER,
		CONSTRAINT price_positive CHECK (price >= 0), CONSTRAINT lang_short CHECK (lang <> ''), PRIMARY KEY (book, lang))`)
	for _, p := range []db.Provider{here, there} {
		mustExec(t, p, "CREATE TABLE books (id INTEGER PRIMARY KEY, author_id INTEGER, FOREIGN KEY (author_id) REFERENCES authors (id))")
	}
	for _, s := range []string{"INSERT INTO authors (id, code) VALUES (1, 'ann')", "INSERT INTO books (id, author_id) VALUES (1, 1)",
		"INSERT INTO editions (book, lang, price) VALUES (1, 'en', 500)"} {
		mustExec(t, here, s)
	}
	exp, _ := db.ExporterFor(here.Kind())
	s := migrate.Match(read2(t, here), read2(t, there), here, here.Editing(), exp)
	if len(s.Skipped) > 0 || len(s.Deletes) > 0 {
		t.Fatalf("skipped %q, deletes %q\n%s", s.Skipped, s.Deletes, scriptSQL(s))
	}
	if _, err := Script(context.Background(), here, scriptSQL(s), 0); err != nil {
		t.Fatalf("%v\n%s", err, scriptSQL(s))
	}
	if d := db.Compare(read2(t, here), read2(t, there)); len(d.Tables) > 0 {
		t.Fatalf("still differs: %+v\n%s", d.Tables, scriptSQL(s))
	}
	if ed := tableOf(t, here, "editions"); !slices.ContainsFunc(ed.Checks, func(c db.Check) bool { return c.Name == "lang_short" }) {
		t.Errorf("checks = %+v, want lang_short by its name", ed.Checks)
	}
	mustExec(t, here, "INSERT INTO editions (book, lang, price) VALUES (1, 'fr', 0)") // a second lang, and 0 allowed
	for _, bad := range []string{"INSERT INTO editions (book, lang, price) VALUES (2, 'en', -1)", "INSERT INTO books (id, author_id) VALUES (2, 9)"} {
		if _, err := Script(context.Background(), here, bad, 0); err == nil {
			t.Errorf("%s ran", bad)
		}
	}
}

// testMatchComputed checks a computed column whose formula changes is dropped and added again,
// its index and the views over it kept; a column turned computed loses its values, so says so.
func testMatchComputed(t *testing.T, h Harness) {
	here, there := h.Open(t), h.Open(t)
	for _, p := range []db.Provider{here, there} {
		mustExec(t, p, "CREATE TABLE totals (n INTEGER PRIMARY KEY)")
	}
	mustExec(t, here, "INSERT INTO totals (n) VALUES (6), (7)")
	mustExec(t, here, `CREATE TABLE items (id INTEGER PRIMARY KEY, price INTEGER, qty INTEGER,
		total INTEGER GENERATED ALWAYS AS (price * qty) STORED, note INTEGER, CONSTRAINT total_ok CHECK (total >= 0), FOREIGN KEY (total) REFERENCES totals (n))`)
	mustExec(t, there, `CREATE TABLE items (id INTEGER PRIMARY KEY, price INTEGER, qty INTEGER,
		total INTEGER GENERATED ALWAYS AS (price * qty + 1) STORED, note INTEGER GENERATED ALWAYS AS (qty * 2) STORED, CONSTRAINT total_ok CHECK (total >= 0), FOREIGN KEY (total) REFERENCES totals (n))`)
	for _, p := range []db.Provider{here, there} {
		mustExec(t, p, "CREATE INDEX items_total ON items (total)")
		mustExec(t, p, "CREATE VIEW big AS SELECT id, total FROM items WHERE total > 5")
	}
	mustExec(t, here, "INSERT INTO items (id, price, qty, note) VALUES (1, 2, 3, 40)")
	exp, _ := db.ExporterFor(here.Kind())
	s := migrate.Match(read2(t, here), read2(t, there), here, here.Editing(), exp)
	if len(s.Skipped) > 0 || !slices.Equal(s.Deletes, []string{"items.note"}) {
		t.Fatalf("skipped %q, deletes %q\n%s", s.Skipped, s.Deletes, scriptSQL(s))
	}
	if _, err := Script(context.Background(), here, scriptSQL(s), 0); err != nil {
		t.Fatalf("%v\n%s", err, scriptSQL(s))
	}
	if d := db.Compare(read2(t, here), read2(t, there)); len(d.Tables)+len(d.Views) > 0 {
		t.Fatalf("still differs: %+v\n%s", d, scriptSQL(s))
	}
	res, err := Script(context.Background(), here, "SELECT big.total, items.note FROM big JOIN items ON items.id = big.id", 10)
	if err != nil || fmt.Sprint(res.Rows) != "[[7 6]]" {
		t.Errorf("rows = %v (%v), want the new formulas", res.Rows, err)
	}
}
