package studio_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/studio"
)

func TestPreviewCSV(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	if _, err := s.Query(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY, unit_price INTEGER, twice INTEGER GENERATED ALWAYS AS (unit_price * 2) STORED)`, true); err != nil {
		t.Fatal(err)
	}

	t.Run("reads the header, a sample and the row count, and matches columns by name", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("\uFEFFID;Unit Price;Twice;notes\n")
		for i := 1; i <= 30; i++ {
			fmt.Fprintf(&b, "%d;%d;;n%d\n", i, i*10, i)
		}
		p, err := s.PreviewCSV(ctx, "items", "", strings.NewReader(b.String()))
		if err != nil {
			t.Fatal(err)
		}
		if p.Delimiter != ";" || p.Rows != 30 || len(p.Sample) != studio.PreviewRows {
			t.Fatalf("delimiter %q, %d rows, %d sampled; want ;, 30, %d", p.Delimiter, p.Rows, len(p.Sample), studio.PreviewRows)
		}
		if want := []string{"ID", "Unit Price", "Twice", "notes"}; !reflect.DeepEqual(p.Headers, want) {
			t.Fatalf("headers = %q, want %q (BOM dropped)", p.Headers, want)
		}
		// a generated column is the database's to fill, so it is never suggested
		if want := []string{"id", "unit_price", "", ""}; !reflect.DeepEqual(p.Columns, want) {
			t.Fatalf("columns = %q, want %q", p.Columns, want)
		}
		if p.Sample[0][3] != "n1" {
			t.Fatalf("first sample row = %q", p.Sample[0])
		}
	})

	t.Run("finds a comma or a tab when there is no semicolon", func(t *testing.T) {
		for want, csv := range map[string]string{",": "id,unit_price\n1,2\n", "\t": "id\tunit_price\n1\t2\n"} {
			p, err := s.PreviewCSV(ctx, "items", "", strings.NewReader(csv))
			if err != nil || p.Delimiter != want {
				t.Errorf("%q: delimiter %q (%v), want %q", csv, p.Delimiter, err, want)
			}
		}
	})

	t.Run("reads with the delimiter it is given", func(t *testing.T) {
		p, err := s.PreviewCSV(ctx, "items", ",", strings.NewReader("a;b\n1;2\n"))
		if err != nil || p.Delimiter != "," || !reflect.DeepEqual(p.Headers, []string{"a;b"}) {
			t.Fatalf("got %+v (%v), want one column a;b read with commas", p, err)
		}
		if _, err := s.PreviewCSV(ctx, "items", ";;", strings.NewReader("a\n1\n")); !errors.Is(err, studio.ErrInvalid) {
			t.Fatalf("two-character delimiter: err = %v, want ErrInvalid", err)
		}
	})

	t.Run("suggests a column once, for its first header", func(t *testing.T) {
		p, err := s.PreviewCSV(ctx, "items", "", strings.NewReader("id,ID\n1,2\n"))
		if err != nil || !reflect.DeepEqual(p.Columns, []string{"id", ""}) {
			t.Fatalf("columns = %q (%v), want id then none", p.Columns, err)
		}
	})

	t.Run("names the line a malformed file breaks on", func(t *testing.T) {
		_, err := s.PreviewCSV(ctx, "items", "", strings.NewReader("id,unit_price\n1,2\n3,4,5\n"))
		if !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "line 3") {
			t.Fatalf("err = %v, want ErrInvalid naming line 3", err)
		}
	})

	t.Run("refuses an empty file", func(t *testing.T) {
		if _, err := s.PreviewCSV(ctx, "items", "", strings.NewReader("")); !errors.Is(err, studio.ErrInvalid) {
			t.Fatalf("err = %v, want ErrInvalid", err)
		}
	})
}

func TestImportCSV(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	if _, err := s.Query(ctx, `CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL, handle TEXT, note TEXT, city TEXT DEFAULT 'Nairobi',
		twice INTEGER GENERATED ALWAYS AS (id * 2) STORED);
		CREATE VIEW emails AS SELECT email FROM users`, true); err != nil {
		t.Fatal(err)
	}

	t.Run("adds every row; empty cells are NULL and skipped columns take their default", func(t *testing.T) {
		csv := "name,skip me,handle,note\nAda,x,'@ada,\"two\nlines\"\nBo,y,,\n"
		n, err := s.ImportCSV(ctx, studio.CSVImport{Table: "people", Columns: []string{"name", "", "handle", "note"}}, strings.NewReader(csv))
		if err != nil {
			t.Fatal(err)
		}
		if n != 2 {
			t.Fatalf("imported %d rows, want 2", n)
		}
		ada, _ := rowsWhere(s, "people", "name", "Ada")
		bo, _ := rowsWhere(s, "people", "name", "Bo")
		if len(ada) != 1 || str(ada[0]["handle"]) != "@ada" || str(ada[0]["note"]) != "two\nlines" || str(ada[0]["city"]) != "Nairobi" {
			t.Fatalf("Ada = %v, want handle @ada (export's formula guard dropped), a two-line note, city Nairobi", ada)
		}
		if len(bo) != 1 || bo[0]["handle"] != nil || bo[0]["note"] != nil {
			t.Fatalf("Bo = %v, want NULL handle and note", bo)
		}
	})

	t.Run("all or none: a refused row names its line and nothing is added", func(t *testing.T) {
		csv := "name,note\nCy,\"a\nb\"\n,c\nDee,d\n" // a quoted line break before the bad row
		_, err := s.ImportCSV(ctx, studio.CSVImport{Table: "people", Delimiter: ",", Columns: []string{"name", "note"}}, strings.NewReader(csv))
		if !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "line 4") {
			t.Fatalf("err = %v, want ErrInvalid naming line 4 (the NULL name)", err)
		}
		if rows, _ := rowsWhere(s, "people", "name", "Cy"); len(rows) != 0 {
			t.Fatalf("Cy was added although the import failed: %v", rows)
		}
	})

	t.Run("rejects what it cannot write before reaching the database", func(t *testing.T) {
		for name, in := range map[string]studio.CSVImport{
			"unknown table":      {Table: "ghost", Columns: []string{"name"}},
			"a view":             {Table: "emails", Columns: []string{"email"}},
			"unknown column":     {Table: "people", Columns: []string{"ghost"}},
			"generated column":   {Table: "people", Columns: []string{"twice"}},
			"a column twice":     {Table: "people", Columns: []string{"name", "name"}},
			"nothing to import":  {Table: "people", Columns: []string{"", ""}},
			"more than the file": {Table: "people", Columns: []string{"name", "note", "city"}},
		} {
			if _, err := s.ImportCSV(ctx, in, strings.NewReader("a,b\n1,2\n")); !errors.Is(err, studio.ErrInvalid) {
				t.Errorf("%s: err = %v, want ErrInvalid", name, err)
			}
		}
	})

	t.Run("says a generated column is the database's to fill", func(t *testing.T) {
		_, err := s.ImportCSV(ctx, studio.CSVImport{Table: "people", Columns: []string{"name", "twice"}}, strings.NewReader("a,b\nx,2\n"))
		if !errors.Is(err, studio.ErrInvalid) || !strings.Contains(err.Error(), "twice is generated by the database") {
			t.Fatalf("err = %v, want ErrInvalid saying twice is generated", err)
		}
	})

	t.Run("refuses a file with no rows under its header", func(t *testing.T) {
		if _, err := s.ImportCSV(ctx, studio.CSVImport{Table: "people", Columns: []string{"name"}}, strings.NewReader("name\n")); !errors.Is(err, studio.ErrInvalid) {
			t.Fatalf("err = %v, want ErrInvalid", err)
		}
	})
}
