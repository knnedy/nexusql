package dbtest

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

// testViews: a view is read as a view, with its columns and definition, never as a table.
func testViews(t *testing.T, h Harness) {
	p := h.Open(t)
	mustExec(t, p, `CREATE TABLE books (id INTEGER PRIMARY KEY, title VARCHAR(80) NOT NULL, price INTEGER NOT NULL)`)
	mustExec(t, p, `CREATE VIEW cheap_books AS SELECT id, title FROM books WHERE price < 10`)
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("cheap_books"); ok {
		t.Errorf("cheap_books is listed as a table")
	}
	if len(sch.Views) != 1 {
		t.Fatalf("views = %+v, want cheap_books", sch.Views)
	}
	v := sch.Views[0]
	var cols []string
	for _, f := range v.Fields {
		cols = append(cols, f.Name)
	}
	if v.Name != "cheap_books" || strings.Join(cols, ",") != "id,title" {
		t.Errorf("view %s has columns %v, want cheap_books with id,title", v.Name, cols)
	}
	if def := strings.ToLower(v.Definition); !strings.HasPrefix(strings.TrimSpace(def), "select") || !strings.Contains(def, "price") {
		t.Errorf("definition = %q, want the SELECT", v.Definition)
	}
	if own := p.DefaultSchema(); own != "" && strings.Contains(v.Definition, own) {
		t.Errorf("definition %q names schema %s, so it only works there", v.Definition, own)
	}
}

// testMaterialized: a materialized view is a view with its stored-rows flag and its indexes.
func testMaterialized(t *testing.T, h Harness) {
	if h.Materialized == nil {
		t.Skip("dialect has no materialized views")
	}
	p := h.Open(t)
	for _, stmt := range h.Materialized {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("top_books"); ok {
		t.Errorf("top_books is listed as a table")
	}
	i := slices.IndexFunc(sch.Views, func(v db.View) bool { return v.Name == "top_books" })
	if i < 0 {
		t.Fatalf("views = %+v, want top_books", sch.Views)
	}
	v := sch.Views[i]
	var cols []string
	for _, f := range v.Fields {
		cols = append(cols, f.Name+":"+string(f.Type))
	}
	if !v.Materialized || strings.Join(cols, ",") != "id:integer,title:varchar" {
		t.Errorf("top_books = materialized %v, columns %v; want materialized with id:integer,title:varchar", v.Materialized, cols)
	}
	if def := strings.ToLower(v.Definition); !strings.HasPrefix(strings.TrimSpace(def), "select") || !strings.Contains(def, "price") {
		t.Errorf("definition = %q, want the SELECT", v.Definition)
	}
	if v.Unpopulated {
		t.Errorf("top_books is marked unpopulated")
	}
	if e := slices.IndexFunc(sch.Views, func(v db.View) bool { return v.Name == "empty_books" }); e < 0 || !sch.Views[e].Unpopulated {
		t.Errorf("empty_books, created WITH NO DATA, is not marked unpopulated: %+v", sch.Views)
	}
	want := []db.Index{{Name: "top_books_id", Columns: []string{"id"}, Parts: []db.IndexPart{{Column: "id"}}, Unique: true}}
	if !slices.EqualFunc(v.Indexes, want, func(a, b db.Index) bool {
		return a.Name == b.Name && a.Unique == b.Unique && slices.Equal(a.Columns, b.Columns) && slices.Equal(a.Parts, b.Parts)
	}) {
		t.Errorf("indexes = %+v, want %+v", v.Indexes, want)
	}
}
