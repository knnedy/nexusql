package studio_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/rowdiff"
	"github.com/knnedy/nexusql/internal/studio"
)

// events spans three pages of reads.
const events = `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 2500) INSERT INTO events SELECT i, i, i / 4.0, X'00' FROM n`

// blobs is keyed by values with no plain text form, so its reads page by offset.
const blobs = `CREATE TABLE blobs (k BLOB PRIMARY KEY, n INTEGER); WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 1100) INSERT INTO blobs SELECT CAST(printf('%05d', i) AS BLOB), i FROM n`

// twoShops opens "here" after saving "there"; the shops differ in a few rows and columns.
func twoShops(t *testing.T, cfg studio.Config) (*studio.Service, string) {
	t.Helper()
	ctx := context.Background()
	s := newServiceWith(t, cfg)
	there, err := s.Connect(ctx, dbtest.SQLiteFile(t, "there.db"), "there")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT, country TEXT)`,
		`INSERT INTO customers VALUES (1, 'Ada', 'Kenya'), (2, 'Bo', 'Chile'), (3, 'Cy', 'Peru'), (4, 'Di', 'Chile'), (5, 'Ed', 'Peru')`,
		`CREATE TABLE products (sku TEXT PRIMARY KEY, price INTEGER, total INTEGER GENERATED ALWAYS AS (price * 2))`,
		`INSERT INTO products (sku, price) VALUES ('SKU-1', 10), ('SKU-2', 20)`,
		`CREATE TABLE logs (note TEXT)`, `CREATE TABLE only_there (id INTEGER PRIMARY KEY)`,
		`ALTER TABLE customers ADD COLUMN email TEXT`,
		`CREATE TABLE events (id INTEGER PRIMARY KEY, n INTEGER, ratio REAL, raw BLOB)`, events,
		`CREATE TABLE tags (name TEXT NOT NULL UNIQUE, uses INTEGER, note TEXT)`, `INSERT INTO tags VALUES ('a', 1, ''), ('b', 2, NULL)`,
		`CREATE TABLE pairs (a INTEGER PRIMARY KEY, b INTEGER)`,
		`CREATE TABLE codes (code TEXT UNIQUE, n INTEGER)`, blobs,
		`CREATE TABLE shift (id INTEGER PRIMARY KEY, x TEXT, y TEXT)`, `INSERT INTO shift VALUES (1, 'ab', 'c')`,
		`CREATE TABLE calc_here (id INTEGER PRIMARY KEY, price INTEGER, total INTEGER)`, `INSERT INTO calc_here VALUES (1, 2, 99)`,
		`CREATE TABLE calc_there (id INTEGER PRIMARY KEY, price INTEGER, total INTEGER GENERATED ALWAYS AS (price * 5))`, `INSERT INTO calc_there (id, price) VALUES (1, 2)`,
		`CREATE TABLE uniq (code TEXT NOT NULL, n INTEGER)`)
	if _, err := s.Connect(ctx, sqliteURI(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, `CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT, country TEXT, vip INTEGER)`,
		`INSERT INTO customers VALUES (1, 'Ada', 'Kenya', 0), (2, 'Bo', 'Peru', 1), (3, 'Cy', 'Peru', 0), (4, 'Di', 'Ghana', 0), (6, 'Fa', 'Mali', 0), (7, 'Gu', 'Togo', 0)`,
		`CREATE TABLE products (sku TEXT PRIMARY KEY, price INTEGER, total INTEGER GENERATED ALWAYS AS (price * 3))`,
		`INSERT INTO products (sku, price) VALUES ('SKU-1', 10), ('SKU-2', 20)`,
		`CREATE TABLE logs (note TEXT)`,
		`CREATE TABLE events (id INTEGER PRIMARY KEY, n INTEGER, ratio REAL, raw BLOB)`, events,
		`UPDATE events SET raw = X'01' WHERE id = 7`, `UPDATE events SET ratio = 0.3 WHERE id = 1500`, `UPDATE events SET n = -1 WHERE id = 2400`,
		`CREATE TABLE tags (name TEXT NOT NULL UNIQUE, uses INTEGER, note TEXT)`, `INSERT INTO tags VALUES ('a', 1, NULL), ('b', 5, NULL)`,
		`CREATE TABLE pairs (a INTEGER, b INTEGER PRIMARY KEY)`,
		`CREATE TABLE codes (code TEXT UNIQUE, n INTEGER)`, blobs, `UPDATE blobs SET n = 0 WHERE n = 1050`,
		`CREATE TABLE shift (id INTEGER PRIMARY KEY, x TEXT, y TEXT)`, `INSERT INTO shift VALUES (1, 'a', 'bc')`,
		`CREATE TABLE calc_here (id INTEGER PRIMARY KEY, price INTEGER, total INTEGER GENERATED ALWAYS AS (price * 2))`, `INSERT INTO calc_here (id, price) VALUES (1, 2)`,
		`CREATE TABLE calc_there (id INTEGER PRIMARY KEY, price INTEGER, total INTEGER)`, `INSERT INTO calc_there VALUES (1, 2, 99)`,
		`CREATE TABLE uniq (code TEXT NOT NULL UNIQUE, n INTEGER)`)
	return s, there.ProjectID
}

func table(t *testing.T, got studio.RowComparison, name string) rowdiff.Table {
	t.Helper()
	for _, tb := range got.Tables {
		if tb.Name == name {
			return tb
		}
	}
	t.Fatalf("no %s in %+v", name, got.Tables)
	return rowdiff.Table{}
}

func TestCompareRowsWith(t *testing.T) {
	ctx := context.Background()
	s, there := twoShops(t, studio.Config{})
	got, err := s.CompareRowsWith(ctx, there, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.There.Name != "there" || len(got.Tables) != 12 {
		t.Fatalf("%+v", got)
	}
	c := table(t, got, "customers")
	if fmt.Sprint(c.Key, c.Columns, c.NotCompared, c.HereRows, c.ThereRows) != "[id] [id name country] [vip email] 6 5" {
		t.Errorf("customers %v %v %v %d %d", c.Key, c.Columns, c.NotCompared, c.HereRows, c.ThereRows)
	}
	if c.Counts != (rowdiff.Counts{Changed: 2, OnlyHere: 2, OnlyThere: 1}) || len(c.Changed) != 2 {
		t.Fatalf("counts %+v changed %+v", c.Counts, c.Changed)
	}
	if ch := c.Changed[0]; fmt.Sprint(ch.Here, ch.There, ch.Differs) != "[2 Bo Peru] [2 Bo Chile] [country]" {
		t.Errorf("changed %v %v %v", ch.Here, ch.There, ch.Differs)
	}
	if fmt.Sprint(c.Changed[1].Here[0], c.OnlyHere, c.OnlyThere) != "4 [[6 Fa Mali] [7 Gu Togo]] [[5 Ed Peru]]" {
		t.Errorf("rows %v %v %v", c.Changed[1], c.OnlyHere, c.OnlyThere)
	}
	// A computed column is the database's to work out, so it is not compared.
	p := table(t, got, "products")
	if p.Counts != (rowdiff.Counts{}) || fmt.Sprint(p.Columns, p.NotCompared) != "[sku price] [total]" || p.LeftOut != "" {
		t.Errorf("products %+v", p)
	}
	if l := table(t, got, "logs"); l.LeftOut != "no primary key to pair its rows by" {
		t.Errorf("logs %+v", l)
	}
	if p := table(t, got, "pairs"); p.LeftOut != "its primary key is (b) here and (a) there" {
		t.Errorf("pairs %+v", p)
	}
	e := table(t, got, "events")
	if e.HereRows != 2500 || e.Counts != (rowdiff.Counts{Changed: 3}) {
		t.Fatalf("events %+v", e.Counts)
	}
	for i, want := range []string{"7 [raw]", "1500 [ratio]", "2400 [n]"} {
		if got := fmt.Sprint(e.Changed[i].Here[0], " ", e.Changed[i].Differs); got != want {
			t.Errorf("events change %d: %s, want %s", i, got, want)
		}
	}
	// No primary key, but a required unique column to pair by; NULL is not ''.
	if g := table(t, got, "tags"); fmt.Sprint(g.Key, g.Counts.Changed, g.Changed[0].Differs, g.Changed[1].Here, g.Changed[1].There) != "[name] 2 [note] [b 5 <nil>] [b 2 <nil>]" {
		t.Errorf("tags %+v", g)
	}
	if g := table(t, got, "codes"); g.LeftOut != "no primary key to pair its rows by" {
		t.Errorf("a unique column that may be NULL pairs nothing: %+v", g)
	}
	if b := table(t, got, "blobs"); b.HereRows != 1100 || b.Counts != (rowdiff.Counts{Changed: 1}) {
		t.Errorf("blobs %+v", b.Counts)
	}
	for _, name := range []string{"calc_here", "calc_there"} { // computed on one side only
		if c := table(t, got, name); fmt.Sprint(c.NotCompared, c.Counts) != "[total] {0 0 0}" {
			t.Errorf("%s %+v", name, c)
		}
	}
	if u := table(t, got, "uniq"); u.LeftOut != "no primary key to pair its rows by" {
		t.Errorf("unique here only: %+v", u)
	}
	if sh := table(t, got, "shift"); sh.Counts.Changed != 1 {
		t.Errorf("'ab', 'c' is not 'a', 'bc': %+v", sh.Counts)
	}

	if _, err := s.CompareRowsWith(ctx, "nope", ""); !errors.Is(err, studio.ErrNotFound) {
		t.Errorf("unknown project: %v", err)
	}
}

func TestCompareRowsLimits(t *testing.T) {
	ctx := context.Background()
	s, there := twoShops(t, studio.Config{CompareRowsListed: 3, CompareRowsRead: 5})
	got, err := s.CompareRowsWith(ctx, there, "")
	if err != nil {
		t.Fatal(err)
	}
	if c := table(t, got, "customers"); c.LeftOut != "6 rows, more than the 5 Compare reads per table" || c.Counts != (rowdiff.Counts{}) {
		t.Errorf("customers %+v", c)
	}

	s, there = twoShops(t, studio.Config{CompareRowsListed: 4})
	got, err = s.CompareRowsWith(ctx, there, "")
	if err != nil {
		t.Fatal(err)
	}
	c := table(t, got, "customers")
	if !c.TooMany || c.Counts != (rowdiff.Counts{Changed: 2, OnlyHere: 2, OnlyThere: 1}) || c.Changed != nil || c.OnlyHere != nil || c.OnlyThere != nil {
		t.Errorf("5 differences over 4 listed, the last only there: %+v", c)
	}
}

func TestMatchRowsWith(t *testing.T) {
	ctx := context.Background()
	s, there := twoShops(t, studio.Config{})
	m, err := s.MatchRowsWith(ctx, there, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"BEGIN;\n",
		`INSERT INTO "customers" ("id", "name", "country") VALUES` + "\n  (5, 'Ed', 'Peru');",
		`UPDATE "customers" SET "country" = 'Chile' WHERE "id" IN (2, 4);`,
		`UPDATE "tags" SET "uses" = 2 WHERE "name" = 'b';`,
		`DELETE FROM "customers" WHERE "id" IN (6, 7);`,
		"\nCOMMIT;",
	} {
		if !strings.Contains(m.SQL, want) {
			t.Errorf("no %q in\n%s", want, m.SQL)
		}
	}
	if n := strings.Count(m.SQL, `UPDATE "customers" SET "country" = 'Chile'`); n != 1 {
		t.Errorf("rows changed alike share one UPDATE, not %d", n)
	}
	if fmt.Sprint(m.Deletes) != "[{customers 2 [6 7]}]" || len(m.Skipped) != 0 {
		t.Errorf("deletes %v skipped %v", m.Deletes, m.Skipped)
	}
	if strings.Index(m.SQL, "INSERT") > strings.Index(m.SQL, "UPDATE") || strings.Index(m.SQL, "UPDATE") > strings.Index(m.SQL, "DELETE") {
		t.Errorf("inserts, then updates, then deletes:\n%s", m.SQL)
	}

	if _, err := s.MatchRowsWith(ctx, there, "", true, m.SQL+" "); !errors.Is(err, studio.ErrConflict) {
		t.Errorf("ran SQL that is not what was shown: %v", err)
	}
	if _, err := s.MatchRowsWith(ctx, there, "", true, m.SQL); err != nil {
		t.Fatal(err)
	}
	// What it ran leaves nothing to tell apart.
	got, err := s.CompareRowsWith(ctx, there, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tb := range got.Tables {
		if tb.Counts != (rowdiff.Counts{}) {
			t.Errorf("%s still differs: %+v", tb.Name, tb)
		}
	}
	if _, err := s.MatchRowsWith(ctx, there, "", true, ""); !errors.Is(err, studio.ErrInvalid) {
		t.Errorf("nothing left to run: %v", err)
	}
}

func TestMatchRowsSkipsWhatIsNotListed(t *testing.T) {
	s, there := twoShops(t, studio.Config{CompareRowsListed: 4})
	m, err := s.MatchRowsWith(context.Background(), there, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m.SQL, `"customers"`) || fmt.Sprint(m.Skipped) != "[customers: 5 differences, more than Compare lists; copy its rows with Export, SQL data, instead]" {
		t.Errorf("skipped %v\n%s", m.Skipped, m.SQL)
	}
}

// Parents go in before their children and out after them; a two-column key names each row.
func TestMatchRowsKeepsKeysWhole(t *testing.T) {
	ctx := context.Background()
	s := newService(t)
	schema := []string{`CREATE TABLE authors (id INTEGER PRIMARY KEY, name TEXT)`,
		`CREATE TABLE books (id INTEGER PRIMARY KEY, author_id INTEGER NOT NULL REFERENCES authors (id))`,
		`CREATE TABLE book_tags (book_id INTEGER, tag TEXT, note TEXT, PRIMARY KEY (book_id, tag))`}
	there, err := s.Connect(ctx, dbtest.SQLiteFile(t, "there.db"), "there")
	if err != nil {
		t.Fatal(err)
	}
	run(t, s, schema...)
	run(t, s, `INSERT INTO authors VALUES (1, 'Ann'), (3, 'Cy'), (4, 'Di')`, `INSERT INTO books VALUES (1, 1), (3, 3)`,
		`INSERT INTO book_tags VALUES (1, 'a', 'x'), (1, 'b', 'y')`)
	if _, err := s.Connect(ctx, sqliteURI(t), "here"); err != nil {
		t.Fatal(err)
	}
	run(t, s, schema...)
	run(t, s, `INSERT INTO authors VALUES (1, 'Ann'), (2, 'Bo')`, `INSERT INTO books VALUES (1, 1), (2, 2)`,
		`INSERT INTO book_tags VALUES (1, 'a', 'changed'), (1, 'c', 'z')`)

	m, err := s.MatchRowsWith(ctx, there.ProjectID, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) int {
		i := strings.Index(m.SQL, s)
		if i < 0 {
			t.Fatalf("no %q in\n%s", s, m.SQL)
		}
		return i
	}
	if !(at(`INSERT INTO "authors"`) < at(`INSERT INTO "books"`) && at(`DELETE FROM "books"`) < at(`DELETE FROM "authors"`)) {
		t.Errorf("parents in first, out last:\n%s", m.SQL)
	}
	at(`UPDATE "book_tags" SET "note" = 'x' WHERE "book_id" = 1 AND "tag" = 'a';`)
	at(`INSERT INTO "authors" ("id", "name") VALUES` + "\n  (3, 'Cy'),\n  (4, 'Di');")
	at(`DELETE FROM "book_tags" WHERE "book_id" = 1 AND "tag" = 'c';`)
	if fmt.Sprint(m.Deletes) != "[{authors 1 [2]} {book_tags 1 [1, c]} {books 1 [2]}]" {
		t.Errorf("deletes %v", m.Deletes)
	}
	if _, err := s.MatchRowsWith(ctx, there.ProjectID, "", true, m.SQL); err != nil {
		t.Fatal(err)
	}
	m, err = s.MatchRowsWith(ctx, there.ProjectID, "", false, "")
	if err != nil || m.SQL != "" || m.Statements != 0 {
		t.Errorf("left after running: %q %v", m.SQL, err)
	}
}
