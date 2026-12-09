package dbtest

import (
	"context"
	"encoding/json"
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
			mustExec(t, here, strings.Join(s.Statements, "\n"))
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

// testMatchLimits checks a change the database can't make in place is named, not written.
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
	if d.Change.Columns {
		if !slices.Equal(s.Skipped, []string{migrations}) || len(s.Statements) == 0 {
			t.Fatalf("statements %q, skipped %q", s.Statements, s.Skipped)
		}
		return
	}
	if want := []string{"notes: changing the reference (person_id) needs the table rebuilt", "notes.body: changing its required and default needs the table rebuilt", migrations}; !slices.Equal(s.Skipped, want) || len(s.Statements) > 0 {
		t.Fatalf("statements %q, skipped %q, want %q", s.Statements, s.Skipped, want)
	}
}
