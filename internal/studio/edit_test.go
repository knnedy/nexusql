package studio_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/studio"
)

func loansSpec() studio.TableSpec {
	return studio.TableSpec{Name: "loans", Columns: []studio.ColumnSpec{
		{Name: "id", Kind: "auto_number", Key: "primary"},
		{Name: "user_id", Required: true, References: &studio.RefSpec{Table: "users", Column: "id", OnDelete: "CASCADE"}},
		{Name: "note", Kind: "text", Default: studio.DefaultSpec{Kind: "value", Value: "hi"}},
	}}
}

func tableNames(t *testing.T, s *studio.Service) []string {
	t.Helper()
	sch, err := s.Schema(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, tb := range sch.Tables {
		out = append(out, tb.Name)
	}
	return out
}

func TestEditing(t *testing.T) {
	s := connected(t)
	info, err := s.Editing()
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Types) != 11 || info.Types[0].Kind != "text" || info.Types[0].Type != "TEXT" {
		t.Fatalf("types = %+v, want the 11 kinds with SQLite's types", info.Types)
	}
	if info.Add.Unique || !info.Add.RequiredNeedsDefault {
		t.Fatalf("add = %+v, want SQLite's limits", info.Add)
	}
}

func TestCreateTable(t *testing.T) {
	ctx := context.Background()
	s := connected(t)

	t.Run("a preview writes the SQL and runs nothing", func(t *testing.T) {
		sql, err := s.CreateTable(ctx, loansSpec(), false)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(sql, `CREATE TABLE "loans" (`) || !strings.Contains(sql, `REFERENCES "users" ("id") ON DELETE CASCADE`) {
			t.Fatalf("sql = %s", sql)
		}
		if slices.Contains(tableNames(t, s), "loans") {
			t.Fatal("a preview created the table")
		}
	})

	t.Run("runs it, and the schema shows the table at once", func(t *testing.T) {
		if _, err := s.CreateTable(ctx, loansSpec(), true); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(tableNames(t, s), "loans") {
			t.Fatal("loans not in the schema")
		}
	})

	for _, c := range []struct {
		name string
		edit func(*studio.TableSpec)
		want error
		says string
	}{
		{"a taken name, in any case", func(sp *studio.TableSpec) { sp.Name = "USERS" }, studio.ErrConflict, "already exists"},
		{"no name", func(sp *studio.TableSpec) { sp.Name = "  " }, studio.ErrInvalid, "name"},
		{"a name too long", func(sp *studio.TableSpec) { sp.Name = strings.Repeat("a", 64) }, studio.ErrInvalid, "63"},
		{"a control character", func(sp *studio.TableSpec) { sp.Name = "a\nb" }, studio.ErrInvalid, "character"},
		{"a blank column name", func(sp *studio.TableSpec) { sp.Name = "x"; sp.Columns[2].Name = "" }, studio.ErrInvalid, "name"},
		{"two columns of one name", func(sp *studio.TableSpec) { sp.Name = "x"; sp.Columns[2].Name = "USER_ID" }, studio.ErrInvalid, "twice"},
		{"a reference to no table", func(sp *studio.TableSpec) { sp.Name = "x"; sp.Columns[1].References.Table = "ghosts" }, studio.ErrInvalid, "ghosts"},
		{"a reference to a column that is no key", func(sp *studio.TableSpec) { sp.Name = "x"; sp.Columns[1].References.Column = "email" }, studio.ErrInvalid, "key"},
		{"an unknown default kind", func(sp *studio.TableSpec) { sp.Name = "x"; sp.Columns[2].Default.Kind = "random" }, studio.ErrInvalid, "default"},
		{"what the builder refuses", func(sp *studio.TableSpec) { sp.Name = "x"; sp.Columns[2].Kind = "money" }, studio.ErrInvalid, "type"},
	} {
		t.Run("refuses "+c.name, func(t *testing.T) {
			sp := loansSpec()
			c.edit(&sp)
			_, err := s.CreateTable(ctx, sp, false)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("err = %v, want %v saying %q", err, c.want, c.says)
			}
		})
	}

	t.Run("a refusal from the database comes back as invalid", func(t *testing.T) {
		sp := studio.TableSpec{Name: "sqlite_mine", Columns: []studio.ColumnSpec{{Name: "n", Kind: "integer"}}}
		_, err := s.CreateTable(ctx, sp, true)
		if !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "reserved") {
			t.Fatalf("err = %v, want SQLite's own refusal", err)
		}
	})

	t.Run("read-only previews but does not run", func(t *testing.T) {
		if err := s.SetReadOnly(true); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.SetReadOnly(false) }()
		sp := loansSpec()
		sp.Name = "kept_out"
		if _, err := s.CreateTable(ctx, sp, false); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CreateTable(ctx, sp, true); !errors.Is(err, studio.ErrConflict) || !strings.Contains(err.Error(), "read-only") {
			t.Fatalf("err = %v, want read-only", err)
		}
	})
}

// withPosts adds posts, pointing to users, with a row and an index; and tags, with no key.
func withPosts(t *testing.T, s *studio.Service) {
	t.Helper()
	for _, q := range []string{
		`CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER, title TEXT, body TEXT, FOREIGN KEY (user_id) REFERENCES users (id))`,
		`CREATE INDEX posts_title ON posts (title)`,
		`INSERT INTO posts (user_id, title, body) VALUES (1, 'Hello', 'first')`,
		`CREATE TABLE tags (a TEXT, b TEXT)`,
	} {
		if _, err := s.Query(context.Background(), q, true); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

func columnNames(t *testing.T, s *studio.Service, table string) []string {
	t.Helper()
	sch, err := s.Schema(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tb := range sch.Tables {
		if tb.Name == table {
			var out []string
			for _, f := range tb.Fields {
				out = append(out, f.Name)
			}
			return out
		}
	}
	t.Fatalf("no table %s", table)
	return nil
}

func TestTableEditing(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	withPosts(t, s)

	users, err := s.TableEditing(ctx, "users")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"id": "id is the primary key."}; !maps.Equal(users.Locked, want) {
		t.Fatalf("locked = %v, want %v", users.Locked, want)
	}
	if want := []studio.PointingKey{{Table: "posts", Columns: []string{"user_id"}, To: []string{"id"}}}; !slices.EqualFunc(users.PointedToBy, want, func(a, b studio.PointingKey) bool {
		return a.Table == b.Table && slices.Equal(a.Columns, b.Columns) && slices.Equal(a.To, b.To)
	}) {
		t.Fatalf("pointedToBy = %+v, want %+v", users.PointedToBy, want)
	}
	posts, err := s.TableEditing(ctx, "posts")
	if err != nil {
		t.Fatal(err)
	}
	if len(posts.Locked) != 3 || posts.Locked["title"] == "" || posts.Locked["user_id"] == "" || posts.Locked["body"] != "" {
		t.Fatalf("locked = %v, want id, user_id and title (SQLite's limits)", posts.Locked)
	}
	if len(posts.PointedToBy) != 0 {
		t.Fatalf("pointedToBy = %+v, want none", posts.PointedToBy)
	}
	if _, err := s.TableEditing(ctx, "ghosts"); !errors.Is(err, studio.ErrInvalid) {
		t.Fatalf("err = %v, want invalid", err)
	}
}

func TestAlterTable(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	withPosts(t, s)
	spec := studio.ChangeSpec{
		Renames: []studio.RenameSpec{{From: "title", To: "heading"}},
		Drops:   []string{"body"},
		Adds:    []studio.ColumnSpec{{Name: "score", Kind: "integer", Default: studio.DefaultSpec{Kind: "value", Value: "0"}}},
	}

	t.Run("a preview writes every change in one transaction and runs nothing", func(t *testing.T) {
		sql, err := s.AlterTable(ctx, "posts", spec, false)
		if err != nil {
			t.Fatal(err)
		}
		want := "BEGIN;\n" +
			`ALTER TABLE "posts" DROP COLUMN "body";` + "\n" +
			`ALTER TABLE "posts" RENAME COLUMN "title" TO "heading";` + "\n" +
			`ALTER TABLE "posts" ADD COLUMN "score" INTEGER DEFAULT 0;` + "\n" +
			"COMMIT;"
		if sql != want {
			t.Fatalf("sql =\n%s\nwant\n%s", sql, want)
		}
		if got := columnNames(t, s, "posts"); !slices.Equal(got, []string{"id", "user_id", "title", "body"}) {
			t.Fatalf("columns = %v, a preview changed them", got)
		}
	})

	t.Run("one change needs no transaction", func(t *testing.T) {
		sql, err := s.AlterTable(ctx, "users", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "email", To: "mail"}}}, false)
		if err != nil || sql != `ALTER TABLE "users" RENAME COLUMN "email" TO "mail";` {
			t.Fatalf("sql = %s, %v", sql, err)
		}
	})

	for _, c := range []struct {
		name  string
		table string
		spec  studio.ChangeSpec
		want  error
		says  string
	}{
		{"nothing to change", "posts", studio.ChangeSpec{}, studio.ErrInvalid, "nothing"},
		{"an unknown table", "ghosts", spec, studio.ErrInvalid, "ghosts"},
		{"renaming no column", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "nope", To: "x"}}}, studio.ErrInvalid, "nope"},
		{"renaming to a blank name", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "body", To: " "}}}, studio.ErrInvalid, "name"},
		{"renaming one column twice", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "body", To: "a"}, {From: "body", To: "b"}}}, studio.ErrInvalid, "twice"},
		{"renaming onto a column still there", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "body", To: "Title"}}}, studio.ErrConflict, "already has a column named title"},
		{"two columns ending with one name", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "body", To: "text"}, {From: "title", To: "TEXT"}}}, studio.ErrConflict, "two columns named"},
		{"deleting no column", "posts", studio.ChangeSpec{Drops: []string{"nope"}}, studio.ErrInvalid, "nope"},
		{"deleting one column twice", "posts", studio.ChangeSpec{Drops: []string{"body", "body"}}, studio.ErrInvalid, "twice"},
		{"renaming and deleting one column", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "body", To: "b"}}, Drops: []string{"body"}}, studio.ErrInvalid, "both"},
		{"deleting what the database won't", "users", studio.ChangeSpec{Drops: []string{"id"}}, studio.ErrConflict, "primary key"},
		{"deleting what SQLite won't", "posts", studio.ChangeSpec{Drops: []string{"title"}}, studio.ErrConflict, "indexed"},
		{"deleting every column", "tags", studio.ChangeSpec{Drops: []string{"a", "b"}, Adds: []studio.ColumnSpec{{Name: "x", Kind: "text"}}}, studio.ErrInvalid, "at least one"},
		{"adding a taken name", "users", studio.ChangeSpec{Adds: []studio.ColumnSpec{{Name: "Email", Kind: "text"}}}, studio.ErrConflict, "already has a column named email"},
		{"adding what SQLite cannot add", "users", studio.ChangeSpec{Adds: []studio.ColumnSpec{{Name: "code", Kind: "text", Key: "unique"}}}, studio.ErrInvalid, "unique"},
		{"the current time on a date", "users", studio.ChangeSpec{Adds: []studio.ColumnSpec{{Name: "d", Kind: "date", Default: studio.DefaultSpec{Kind: "now"}}}}, studio.ErrInvalid, "current time"},
	} {
		t.Run("refuses "+c.name, func(t *testing.T) {
			_, err := s.AlterTable(ctx, c.table, c.spec, false)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("err = %v, want %v saying %q", err, c.want, c.says)
			}
		})
	}

	t.Run("a change of case is a rename; a name renamed away can be added", func(t *testing.T) {
		sql, err := s.AlterTable(ctx, "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "title", To: "Title"}, {From: "body", To: "text"}}, Adds: []studio.ColumnSpec{{Name: "body", Kind: "text"}}}, false)
		if err != nil || !strings.Contains(sql, `RENAME COLUMN "title" TO "Title"`) || !strings.Contains(sql, `ADD COLUMN "body" TEXT`) {
			t.Fatalf("sql = %s, %v", sql, err)
		}
		if _, err := s.AlterTable(ctx, "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "title", To: "title"}}}, false); !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "nothing") {
			t.Fatalf("err = %v, want nothing to change", err)
		}
	})

	t.Run("a name freed by a deleted column can be taken", func(t *testing.T) {
		_, err := s.AlterTable(ctx, "posts", studio.ChangeSpec{Drops: []string{"body"}, Renames: []studio.RenameSpec{{From: "title", To: "body"}}}, false)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("a refusal part way changes nothing, and says so", func(t *testing.T) {
		if _, err := s.Query(ctx, `CREATE VIEW post_bodies AS SELECT body FROM posts`, true); err != nil {
			t.Fatal(err)
		}
		_, err := s.AlterTable(ctx, "posts", spec, true)
		if !errors.Is(err, studio.ErrInvalid) || !strings.HasPrefix(err.Error(), "nothing was changed: ") {
			t.Fatalf("err = %v, want nothing changed and SQLite's refusal", err)
		}
		if got := columnNames(t, s, "posts"); !slices.Equal(got, []string{"id", "user_id", "title", "body"}) {
			t.Fatalf("columns = %v, want them as they were", got)
		}
		if _, err := s.Query(ctx, `DROP VIEW post_bodies`, true); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("read-only previews but does not run", func(t *testing.T) {
		if err := s.SetReadOnly(true); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = s.SetReadOnly(false) }()
		if _, err := s.AlterTable(ctx, "posts", spec, true); !errors.Is(err, studio.ErrConflict) || !strings.Contains(err.Error(), "read-only") {
			t.Fatalf("err = %v, want read-only", err)
		}
	})

	t.Run("runs them, keeping the values of renamed columns", func(t *testing.T) {
		if _, err := s.AlterTable(ctx, "posts", spec, true); err != nil {
			t.Fatal(err)
		}
		if got := columnNames(t, s, "posts"); !slices.Equal(got, []string{"id", "user_id", "heading", "score"}) {
			t.Fatalf("columns = %v", got)
		}
		if rows, err := rowsWhere(s, "posts", "heading", "Hello"); err != nil || len(rows) != 1 {
			t.Fatalf("rows with heading Hello = %v, %v", rows, err)
		}
	})
}

func TestDropTable(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	withPosts(t, s)

	if _, err := s.DropTable(ctx, "users", false); !errors.Is(err, studio.ErrConflict) || !strings.Contains(err.Error(), "posts points to users") {
		t.Fatalf("err = %v, want refused while posts points to it", err)
	}
	if _, err := s.DropTable(ctx, "ghosts", false); !errors.Is(err, studio.ErrInvalid) {
		t.Fatalf("err = %v, want invalid", err)
	}
	sql, err := s.DropTable(ctx, "posts", false)
	if err != nil || sql != `DROP TABLE "posts";` {
		t.Fatalf("sql = %s, %v", sql, err)
	}
	if !slices.Contains(tableNames(t, s), "posts") {
		t.Fatal("a preview dropped the table")
	}
	if err := s.SetReadOnly(true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DropTable(ctx, "posts", true); !errors.Is(err, studio.ErrConflict) || !strings.Contains(err.Error(), "read-only") {
		t.Fatalf("err = %v, want read-only", err)
	}
	if err := s.SetReadOnly(false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DropTable(ctx, "posts", true); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(tableNames(t, s), "posts") {
		t.Fatal("posts is still there")
	}
	if _, err := s.DropTable(ctx, "users", true); err != nil {
		t.Fatalf("users, pointed to by nothing now: %v", err)
	}
}

func TestColumnChangeChecks(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	withPosts(t, s)
	yes := true
	ref := &studio.RefSpec{Table: "users", Column: "id"}
	for _, q := range []string{`CREATE TABLE codes (code TEXT UNIQUE)`, `CREATE TABLE uses (code TEXT REFERENCES codes (code))`} {
		if _, err := s.Query(ctx, q, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AlterTable(ctx, "codes", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "code", Kind: "integer"}}}, false); !errors.Is(err, studio.ErrConflict) || !strings.Contains(err.Error(), "point to code") {
		t.Fatalf("err = %v, want the keys pointing to it named", err)
	}
	for _, c := range []struct {
		name string
		spec studio.ChangeSpec
		want error
		says string
	}{
		{"an unknown column", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "nope", Required: &yes}}}, studio.ErrInvalid, "nope"},
		{"nothing in it", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title"}}}, studio.ErrInvalid, "nothing to change in title"},
		{"twice", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", Required: &yes}, {Column: "title", Kind: "text"}}}, studio.ErrInvalid, "changed twice"},
		{"changed and deleted", studio.ChangeSpec{Drops: []string{"body"}, Changes: []studio.ColumnChangeSpec{{Column: "body", Required: &yes}}}, studio.ErrInvalid, "both changed and deleted"},
		{"a reference both set and dropped", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", Reference: ref, DropReference: true}}}, studio.ErrInvalid, "either"},
		{"dropping a reference it hasn't", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", DropReference: true}}}, studio.ErrInvalid, "doesn't reference"},
		{"the type of a referencing column", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "user_id", Kind: "text"}}}, studio.ErrConflict, "takes the type of the key it references"},
		{"a reference that isn't a key", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", Reference: &studio.RefSpec{Table: "posts", Column: "body"}}}}, studio.ErrInvalid, "not a key"},
		{"the type of a column given a reference", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", Kind: "integer", Reference: ref}}}, studio.ErrConflict, "takes the type of the key it references"},
		{"set to null, yet required", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", Required: &yes, Reference: &studio.RefSpec{Table: "users", Column: "id", OnDelete: "SET NULL"}}}}, studio.ErrInvalid, "set to null"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.AlterTable(ctx, "posts", c.spec, false)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("err = %v, want %v saying %q", err, c.want, c.says)
			}
		})
	}
	info, err := s.Editing()
	if err != nil || !info.Change.Columns || !info.Rebuild {
		t.Fatalf("SQLite should change columns through a rebuild: %+v (err %v)", info, err)
	}
}

// SQLite changes a column by copying the table into a new shape: rows, renames, the tables
// pointing to it, its indexes and views all come through.
func TestAlterTableRebuild(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	withPosts(t, s)
	run(t, s, `CREATE TABLE notes (id INTEGER PRIMARY KEY, post_id INTEGER NOT NULL REFERENCES posts (id) ON DELETE CASCADE)`,
		`INSERT INTO notes (post_id) VALUES (1)`, `CREATE VIEW titles AS SELECT title FROM posts`)
	yes := true
	spec := studio.ChangeSpec{
		Renames:    []studio.RenameSpec{{From: "body", To: "text"}},
		Changes:    []studio.ColumnChangeSpec{{Column: "title", Required: &yes, Default: &studio.DefaultSpec{Kind: "value", Value: "untitled"}}, {Column: "user_id", DropReference: true}},
		Adds:       []studio.ColumnSpec{{Name: "score", Kind: "integer", Default: studio.DefaultSpec{Kind: "value", Value: "0"}}},
		AddIndexes: []studio.IndexSpec{{Name: "posts_score", Columns: []string{"score"}}},
	}
	sql, err := s.AlterTable(ctx, "posts", spec, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"PRAGMA foreign_keys = OFF;\nBEGIN;\n", `"title" TEXT NOT NULL DEFAULT 'untitled'`, `"score" INTEGER DEFAULT 0`,
		`SELECT "id", "user_id", "title", "body" FROM "posts";`, `CREATE INDEX "posts_title" ON "posts" ("title");`, `CREATE INDEX "posts_score"`, "COMMIT;\nPRAGMA foreign_keys = ON;"} {
		if !strings.Contains(sql, want) {
			t.Fatalf("sql =\n%s\nwant it to have %s", sql, want)
		}
	}
	if strings.Contains(sql, "REFERENCES") {
		t.Fatalf("the reference dropped is still in\n%s", sql)
	}
	lone, err := s.AlterTable(ctx, "posts", studio.ChangeSpec{Changes: []studio.ColumnChangeSpec{{Column: "title", Required: &yes}}}, false)
	if err != nil || !strings.Contains(lone, `"title" TEXT NOT NULL`) {
		t.Fatalf("one change alone = %s (%v)", lone, err)
	}
	if _, err := s.AlterTable(ctx, "posts", spec, true); err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string]string{
		"SELECT text || '/' || title || '/' || score FROM posts": "first/Hello/0",
		"SELECT count(*) FROM notes":                             "1",
		"SELECT count(*) FROM titles":                            "1",
	} {
		res, err := s.Query(ctx, q, true)
		if err != nil || fmt.Sprint(res.Rows[0][0]) != want {
			t.Errorf("%s = %v (%v), want %s", q, res.Rows, err, want)
		}
	}
	sch, err := s.Schema(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	posts, _ := sch.Table("posts")
	if f := posts.Fields[2]; f.Name != "title" || f.Nullable || f.DefaultValue == nil {
		t.Errorf("title = %+v, want required with a default", f)
	}
	if slices.ContainsFunc(posts.Fields, func(f db.Field) bool { return f.IsForeignKey }) {
		t.Error("user_id still references users")
	}

	if _, err := s.Query(ctx, "INSERT INTO posts (id, title) VALUES (2, NULL)", true); err == nil {
		t.Error("title takes NULL")
	}
	if _, err := s.Query(ctx, "INSERT INTO notes (post_id) VALUES (99)", true); err == nil {
		t.Error("foreign keys were left off after the rebuild")
	}
	again := studio.ChangeSpec{
		Drops:   []string{"text"},
		Renames: []studio.RenameSpec{{From: "title", To: "heading"}},
		Changes: []studio.ColumnChangeSpec{{Column: "score", Kind: "text"}, {Column: "user_id", Reference: &studio.RefSpec{Table: "users", Column: "id"}}},
	}
	if _, err := s.AlterTable(ctx, "posts", again, true); err != nil {
		t.Fatal(err)
	}
	if sch, err = s.Schema(ctx, ""); err != nil {
		t.Fatal(err)
	}
	posts, _ = sch.Table("posts")
	var cols []string
	for _, f := range posts.Fields {
		cols = append(cols, f.Name+" "+f.NativeType)
	}
	if !slices.Equal(cols, []string{"id INTEGER", "user_id INTEGER", "heading TEXT", "score TEXT"}) {
		t.Errorf("columns = %v", cols)
	}
	if ix := posts.Indexes[slices.IndexFunc(posts.Indexes, func(ix db.Index) bool { return ix.Name == "posts_title" })]; !slices.Equal(ix.Columns, []string{"heading"}) {
		t.Errorf("posts_title = %v, want it on the renamed column", ix.Columns)
	}
	if !slices.ContainsFunc(sch.Relations, func(r db.Relation) bool { return r.SourceTable == "posts" && r.TargetTable == "users" }) {
		t.Error("user_id doesn't reference users")
	}
}

func TestIndexChanges(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	withPosts(t, s)
	for _, q := range []string{
		`CREATE TABLE codes (code TEXT UNIQUE)`,
		`CREATE TABLE coded (code TEXT, alt TEXT)`,
		`CREATE UNIQUE INDEX coded_code ON coded (code)`,
		`CREATE UNIQUE INDEX coded_alt ON coded (alt)`,
		`CREATE TABLE uses (code TEXT REFERENCES coded (code))`,
	} {
		if _, err := s.Query(ctx, q, true); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("drops indexes first and creates them last, on the columns' new names", func(t *testing.T) {
		spec := studio.ChangeSpec{
			DropIndexes: []string{"posts_title"},
			Drops:       []string{"title"}, // indexed, so SQLite refuses it unless the index goes first
			Renames:     []studio.RenameSpec{{From: "body", To: "text"}},
			AddIndexes:  []studio.IndexSpec{{Name: "posts_user_text", Columns: []string{"user_id", "text"}}, {Name: "posts_text_key", Columns: []string{"text"}, Unique: true}},
		}
		sql, err := s.AlterTable(ctx, "posts", spec, false)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(sql, "\n")
		if len(lines) != 7 || !strings.HasPrefix(lines[1], `DROP INDEX `) || !strings.Contains(lines[2], `DROP COLUMN "title"`) ||
			lines[4] != `CREATE INDEX "posts_user_text" ON "posts" ("user_id", "text");` || lines[6] != `COMMIT;` {
			t.Fatalf("sql =\n%s", sql)
		}
		if _, err := s.AlterTable(ctx, "posts", spec, true); err != nil {
			t.Fatal(err)
		}
		sch, _ := s.Schema(ctx, "")
		posts, _ := sch.Table("posts")
		if len(posts.Indexes) != 1 || posts.Indexes[0].Name != "posts_user_text" || len(posts.UniqueKeys) != 1 || posts.UniqueKeys[0].Name != "posts_text_key" {
			t.Fatalf("indexes %+v, unique %+v", posts.Indexes, posts.UniqueKeys)
		}
	})

	for _, c := range []struct {
		name  string
		table string
		spec  studio.ChangeSpec
		want  error
		says  string
	}{
		{"an unknown index", "posts", studio.ChangeSpec{DropIndexes: []string{"nope"}}, studio.ErrInvalid, "no index named nope"},
		{"dropped twice", "posts", studio.ChangeSpec{DropIndexes: []string{"posts_user_text", "posts_user_text"}}, studio.ErrInvalid, "twice"},
		{"no name", "posts", studio.ChangeSpec{AddIndexes: []studio.IndexSpec{{Columns: []string{"text"}}}}, studio.ErrInvalid, "needs a name"},
		{"no columns", "posts", studio.ChangeSpec{AddIndexes: []studio.IndexSpec{{Name: "x"}}}, studio.ErrInvalid, "at least one column"},
		{"a column it won't have", "posts", studio.ChangeSpec{Renames: []studio.RenameSpec{{From: "text", To: "words"}}, AddIndexes: []studio.IndexSpec{{Name: "x", Columns: []string{"text"}}}}, studio.ErrInvalid, "no column text"},
		{"a column twice", "posts", studio.ChangeSpec{AddIndexes: []studio.IndexSpec{{Name: "x", Columns: []string{"text", "text"}}}}, studio.ErrInvalid, "twice"},
		{"a name taken", "posts", studio.ChangeSpec{AddIndexes: []studio.IndexSpec{{Name: "CODED_CODE", Columns: []string{"text"}}}}, studio.ErrConflict, "already exists"},
		{"two of one name", "posts", studio.ChangeSpec{AddIndexes: []studio.IndexSpec{{Name: "x", Columns: []string{"text"}}, {Name: "X", Columns: []string{"user_id"}}}}, studio.ErrInvalid, "two indexes named"},
		{"a key others point to", "coded", studio.ChangeSpec{DropIndexes: []string{"coded_code"}}, studio.ErrConflict, "uses points to it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.AlterTable(ctx, c.table, c.spec, false)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("err = %v, want %v saying %q", err, c.want, c.says)
			}
		})
	}

	t.Run("a dropped index frees its name", func(t *testing.T) {
		if _, err := s.AlterTable(ctx, "posts", studio.ChangeSpec{DropIndexes: []string{"posts_user_text"}, AddIndexes: []studio.IndexSpec{{Name: "posts_user_text", Columns: []string{"user_id"}}}}, false); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("says which indexes can't go, and why", func(t *testing.T) {
		codes, err := s.TableEditing(ctx, "codes")
		if err != nil {
			t.Fatal(err)
		}
		if len(codes.LockedIndexes) != 1 {
			t.Fatalf("codes locked %v, want its UNIQUE", codes.LockedIndexes)
		}
		for name, why := range codes.LockedIndexes {
			if _, err := s.AlterTable(ctx, "codes", studio.ChangeSpec{DropIndexes: []string{name}}, false); !errors.Is(err, studio.ErrConflict) || !strings.Contains(why, "written into the table") || !strings.Contains(err.Error(), why) {
				t.Fatalf("%s: why %q, err %v", name, why, err)
			}
		}
		coded, _ := s.TableEditing(ctx, "coded")
		if len(coded.LockedIndexes) != 1 || coded.LockedIndexes["coded_code"] != "uses points to it." {
			t.Fatalf("coded locked %v", coded.LockedIndexes)
		}
		if posts, _ := s.TableEditing(ctx, "posts"); len(posts.LockedIndexes) != 0 {
			t.Fatalf("posts locked %v", posts.LockedIndexes)
		}
	})
}
