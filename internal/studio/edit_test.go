package studio_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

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

func TestAddColumn(t *testing.T) {
	ctx := context.Background()
	s := connected(t)

	sql, err := s.AddColumn(ctx, "users", studio.ColumnSpec{Name: "active", Kind: "boolean", Required: true, Default: studio.DefaultSpec{Kind: "value", Value: "true"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if sql != `ALTER TABLE "users" ADD COLUMN "active" BOOLEAN NOT NULL DEFAULT 1;` {
		t.Fatalf("sql = %s", sql)
	}
	if rows, err := rowsWhere(s, "users", "active", "true"); err != nil || len(rows) != 2 {
		t.Fatalf("rows with active = %v, %v, want both", rows, err)
	}

	for _, c := range []struct {
		name, table string
		col         studio.ColumnSpec
		want        error
		says        string
	}{
		{"an unknown table", "ghosts", studio.ColumnSpec{Name: "a", Kind: "text"}, studio.ErrInvalid, "ghosts"},
		{"a taken name", "users", studio.ColumnSpec{Name: "Email", Kind: "text"}, studio.ErrConflict, "already has"},
		{"what SQLite cannot add", "users", studio.ColumnSpec{Name: "code", Kind: "text", Key: "unique"}, studio.ErrInvalid, "unique"},
		{"the current time on a date", "users", studio.ColumnSpec{Name: "d", Kind: "date", Default: studio.DefaultSpec{Kind: "now"}}, studio.ErrInvalid, "current time"},
	} {
		t.Run("refuses "+c.name, func(t *testing.T) {
			_, err := s.AddColumn(ctx, c.table, c.col, false)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("err = %v, want %v saying %q", err, c.want, c.says)
			}
		})
	}
}
