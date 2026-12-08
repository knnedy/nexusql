package db

import (
	"encoding/json"
	"testing"
)

func col(name, typ string, nullable bool) Field {
	return Field{Name: name, NativeType: typ, Nullable: nullable}
}

func str(s string) *string { return &s }

func TestCompare(t *testing.T) {
	books := Table{
		Name: "books", PrimaryKey: []string{"id"},
		Fields: []Field{
			col("id", "integer", false), col("title", "text", false), col("pages", "integer", true),
			{Name: "price", NativeType: "integer", Nullable: true, DefaultValue: str("0")},
			{Name: "slug", NativeType: "text", Nullable: true, Generated: &Generated{Expr: "lower(title)"}},
		},
		Unique:  [][]string{{"title"}},
		Indexes: []Index{{Name: "books_pages", Columns: []string{"pages"}, Parts: []IndexPart{{Column: "pages", Desc: true}}}},
		Checks:  []Check{{Name: "pages_positive", Expr: "pages > 0"}},
	}
	here := &Schema{
		Tables:    []Table{books, {Name: "authors", PrimaryKey: []string{"id"}, Fields: []Field{col("id", "integer", false)}}, {Name: "same", Fields: []Field{col("a", "text", true)}}},
		Relations: []Relation{{SourceTable: "books", SourceFields: []string{"pages"}, TargetTable: "authors", TargetFields: []string{"id"}, OnDelete: "CASCADE", ConstraintName: "x"}},
		Views:     []View{{Name: "cheap", Definition: "SELECT 1"}, {Name: "gone", Definition: "SELECT 2"}},
		Enums:     []EnumType{{Name: "mood", Values: []string{"ok", "sad"}}},
	}
	other := books
	other.Fields = []Field{
		col("id", "INTEGER", false), // case doesn't count
		col("title", "varchar(200)", true),
		{Name: "price", NativeType: "integer", Nullable: true, DefaultValue: str("100")},
		{Name: "slug", NativeType: "text", Nullable: true, Generated: &Generated{Expr: "upper(title)"}},
		col("isbn", "text", true),
	}
	other.Unique = [][]string{{"isbn"}}
	other.Indexes = []Index{{Name: "other_name", Columns: []string{"pages"}, Parts: []IndexPart{{Column: "pages", Desc: true}}}, {Name: "t", Columns: []string{"title"}, Parts: []IndexPart{{Column: "title"}}, Where: "title IS NOT NULL"}}
	other.Checks = []Check{{Name: "named_otherwise", Expr: "pages > 0"}}
	there := &Schema{
		Tables:    []Table{{Name: "same", Fields: []Field{col("a", "text", true)}}, other, {Name: "loans", Fields: []Field{col("id", "integer", false)}}},
		Relations: []Relation{{SourceTable: "books", SourceFields: []string{"pages"}, TargetTable: "authors", TargetFields: []string{"id"}, OnDelete: "SET NULL", ConstraintName: "y"}},
		Views:     []View{{Name: "cheap", Definition: "SELECT 10"}, {Name: "new", Definition: "SELECT 3"}},
		Enums:     []EnumType{{Name: "mood", Values: []string{"ok"}}, {Name: "size", Values: []string{"s"}}},
	}

	got, _ := json.MarshalIndent(Compare(here, there), "", " ")
	want := `{
 "tables": [
  {
   "name": "authors",
   "side": "here"
  },
  {
   "name": "books",
   "side": "both",
   "columns": [
    {
     "name": "isbn",
     "side": "there",
     "there": {
      "type": "text"
     }
    },
    {
     "name": "pages",
     "side": "here",
     "here": {
      "type": "integer"
     }
    },
    {
     "name": "price",
     "side": "both",
     "here": {
      "type": "integer",
      "default": "0"
     },
     "there": {
      "type": "integer",
      "default": "100"
     },
     "differs": [
      "default"
     ]
    },
    {
     "name": "slug",
     "side": "both",
     "here": {
      "type": "text",
      "computes": "lower(title)"
     },
     "there": {
      "type": "text",
      "computes": "upper(title)"
     },
     "differs": [
      "computes"
     ]
    },
    {
     "name": "title",
     "side": "both",
     "here": {
      "type": "text",
      "required": true
     },
     "there": {
      "type": "varchar(200)"
     },
     "differs": [
      "type",
      "required"
     ]
    }
   ],
   "keys": [
    {
     "kind": "unique",
     "side": "there",
     "there": "(isbn)"
    },
    {
     "kind": "unique",
     "side": "here",
     "here": "(title)"
    },
    {
     "kind": "reference",
     "side": "both",
     "here": "(pages) → authors (id) on delete cascade",
     "there": "(pages) → authors (id) on delete set null"
    },
    {
     "kind": "index",
     "side": "there",
     "there": "(title) where title IS NOT NULL"
    }
   ]
  },
  {
   "name": "loans",
   "side": "there"
  }
 ],
 "views": [
  {
   "name": "cheap",
   "side": "both",
   "here": "SELECT 1",
   "there": "SELECT 10"
  },
  {
   "name": "gone",
   "side": "here",
   "here": "SELECT 2"
  },
  {
   "name": "new",
   "side": "there",
   "there": "SELECT 3"
  }
 ],
 "enums": [
  {
   "name": "mood",
   "side": "both",
   "here": "ok, sad",
   "there": "ok"
  },
  {
   "name": "size",
   "side": "there",
   "there": "s"
  }
 ]
}`
	if string(got) != want {
		t.Errorf("got\n%s", got)
	}
	if d := Compare(here, here); len(d.Tables)+len(d.Views)+len(d.Enums) != 0 {
		t.Errorf("a schema differs from itself: %+v", d)
	}
}

func TestCompareKeys(t *testing.T) {
	ix := Index{Parts: []IndexPart{{Expr: "lower(name)"}, {Column: "born", Desc: true}}, Unique: true}
	here := &Schema{
		Tables:  []Table{{Name: "people", PrimaryKey: []string{"id"}, Indexes: []Index{ix}, Checks: []Check{{Expr: "born > 0"}}}},
		Outside: []Relation{{SourceTable: "people", SourceFields: []string{"org"}, TargetSchema: "hr", TargetTable: "orgs", TargetFields: []string{"id"}, OnDelete: "NO ACTION"}},
	}
	plain := ix
	plain.Parts = []IndexPart{{Expr: "lower(name)"}, {Column: "born"}}
	there := &Schema{Tables: []Table{{Name: "people", PrimaryKey: []string{"id", "org"}, Indexes: []Index{plain}}}}
	got := Compare(here, there).Tables[0].Keys
	want := []KeyDiff{
		{Kind: "primary key", Side: Both, Here: "(id)", There: "(id, org)"},
		{Kind: "reference", Side: Here, Here: "(org) → hr.orgs (id)"},
		{Kind: "index", Side: Here, Here: "unique (lower(name), born DESC)"},
		{Kind: "index", Side: There, There: "unique (lower(name), born)"},
		{Kind: "check", Side: Here, Here: "born > 0"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("key %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	keyless := Compare(&Schema{Tables: []Table{{Name: "logs"}}}, &Schema{Tables: []Table{{Name: "logs", PrimaryKey: []string{"id"}}}})
	if k := keyless.Tables[0].Keys; len(k) != 1 || k[0] != (KeyDiff{Kind: "primary key", Side: There, There: "(id)"}) {
		t.Errorf("a key on one side only: %+v", k)
	}
}
