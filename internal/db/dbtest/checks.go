package dbtest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/seed"
)

// testChecks: a single-column CHECK that lists string values (IN, or = for one)
// fills Field.Allowed; any other shape leaves it empty.
func testChecks(t *testing.T, h Harness) {
	p := h.Open(t)
	mustExec(t, p, `CREATE TABLE chk (id INTEGER PRIMARY KEY,
		t VARCHAR(20) CHECK (t IN ('x', 'it''s', 'y z')),
		one VARCHAR(10) CHECK (one IN ('solo')),
		eq VARCHAR(10) CHECK (eq = 'only'),
		n INTEGER CHECK (n IN (1, 2)),
		r VARCHAR(10) CHECK (r IN ('a', 'b') OR r IS NULL),
		w VARCHAR(10),
		CHECK (w IN ('k', 'l')))`)
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, ok := sch.Table("chk")
	if !ok {
		t.Fatal("table chk missing")
	}
	want := map[string][]string{
		"t": {"x", "it's", "y z"}, "one": {"solo"}, "eq": {"only"}, "w": {"k", "l"},
		"id": nil, "n": nil, "r": nil,
	}
	for col, vals := range want {
		if got := fieldOf(t, tbl, col).Allowed; !slices.Equal(got, vals) {
			t.Errorf("%s: Allowed = %q, want %q", col, got, vals)
		}
	}

	t.Run("numeric bounds are read, and seeded rows keep to them", func(t *testing.T) {
		mustExec(t, p, `CREATE TABLE rng (id INTEGER PRIMARY KEY,
			rating INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
			pos INTEGER NOT NULL CHECK (pos > 0),
			pct NUMERIC(5,2) NOT NULL CHECK (pct >= 0 AND pct <= 100),
			low INTEGER NOT NULL CHECK (low < -100))`)
		sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		tbl, _ := sch.Table("rng")
		for col, want := range map[string][2]float64{"rating": {1, 5}, "pct": {0, 100}} {
			r := fieldOf(t, tbl, col).Range
			if r == nil || r.Min == nil || r.Max == nil || *r.Min != want[0] || *r.Max != want[1] {
				t.Errorf("%s: Range = %+v, want %v..%v", col, r, want[0], want[1])
			}
		}
		if r := fieldOf(t, tbl, "pos").Range; r == nil || r.Min == nil || *r.Min != 0 || !r.MinExclusive {
			t.Errorf("pos: Range = %+v, want > 0", r)
		}
		res, err := seed.Run(context.Background(), p, sch, seed.Options{RowsPerTable: 30, Tables: map[string]int{"rng": 30}})
		if err != nil || res.RowsInserted["rng"] != 30 {
			t.Fatalf("seeded %d of 30 rows (err %v, problem %q)", res.RowsInserted["rng"], err, res.Problems["rng"])
		}
	})

	t.Run("text lengths are read, and seeded rows keep to them", func(t *testing.T) {
		mustExec(t, p, `CREATE TABLE lens (id INTEGER PRIMARY KEY,
			code VARCHAR(10) NOT NULL CHECK (LENGTH(code) = 3),
			pin VARCHAR(10) NOT NULL CHECK (LENGTH(pin) BETWEEN 4 AND 6),
			name VARCHAR(40) NOT NULL CHECK (LENGTH(name) > 0))`)
		sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		tbl, _ := sch.Table("lens")
		for col, want := range map[string][2]float64{"code": {3, 3}, "pin": {4, 6}} {
			r := fieldOf(t, tbl, col).Length
			if r == nil || r.Min == nil || r.Max == nil || *r.Min != want[0] || *r.Max != want[1] {
				t.Errorf("%s: Length = %+v, want %v..%v", col, r, want[0], want[1])
			}
		}
		if r := fieldOf(t, tbl, "name").Length; r == nil || r.Min == nil || *r.Min != 0 || !r.MinExclusive {
			t.Errorf("name: Length = %+v, want > 0", r)
		}
		res, err := seed.Run(context.Background(), p, sch, seed.Options{RowsPerTable: 30, Tables: map[string]int{"lens": 30}})
		if err != nil || res.RowsInserted["lens"] != 30 {
			t.Fatalf("seeded %d of 30 rows (err %v, problem %q)", res.RowsInserted["lens"], err, res.Problems["lens"])
		}
	})

	t.Run("each table keeps its own checks when their names match", func(t *testing.T) {
		for _, stmt := range []string{ // MariaDB names a column's check after the column
			`CREATE TABLE twin_a (id INTEGER PRIMARY KEY, code VARCHAR(10) CHECK (LENGTH(code) = 2))`,
			`CREATE TABLE twin_b (id INTEGER PRIMARY KEY, code VARCHAR(10) CHECK (LENGTH(code) = 5))`,
		} {
			mustExec(t, p, stmt)
		}
		sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		for table, n := range map[string]float64{"twin_a": 2, "twin_b": 5} {
			tbl, _ := sch.Table(table)
			if r := fieldOf(t, tbl, "code").Length; len(tbl.Checks) != 1 || r == nil || r.Min == nil || *r.Min != n || *r.Max != n {
				t.Errorf("%s: checks %+v, code length %+v, want its own LENGTH(code) = %v", table, tbl.Checks, r, n)
			}
		}
	})

	t.Run("date bounds are read, and seeded rows keep to them", func(t *testing.T) {
		mustExec(t, p, `CREATE TABLE dts (id INTEGER PRIMARY KEY,
			born DATE CHECK (born < '2000-01-01'),
			due DATE NOT NULL CHECK (due >= '2030-01-01'),
			at TIMESTAMP NOT NULL CHECK (at > '2031-06-01 12:00:00'))`)
		sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		tbl, _ := sch.Table("dts")
		due := float64(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
		if r := fieldOf(t, tbl, "due").Range; r == nil || r.Min == nil || *r.Min != due || r.MinExclusive {
			t.Errorf("due: Range = %+v, want >= 2030-01-01 as Unix seconds", r)
		}
		res, err := seed.Run(context.Background(), p, sch, seed.Options{RowsPerTable: 30, NullChance: 0.1, Tables: map[string]int{"dts": 30}})
		if err != nil || res.RowsInserted["dts"] != 30 {
			t.Fatalf("seeded %d of 30 rows (err %v, problem %q)", res.RowsInserted["dts"], err, res.Problems["dts"])
		}
	})

	t.Run("column order is read, and seeded rows keep to it", func(t *testing.T) {
		mustExec(t, p, `CREATE TABLE ord (id INTEGER PRIMARY KEY, lo INTEGER NOT NULL, hi INTEGER NOT NULL,
			starts DATE NOT NULL, ends DATE NOT NULL, CHECK (lo <= hi), CHECK (ends > starts))`)
		sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		tbl, _ := sch.Table("ord")
		var got []string
		for _, o := range tbl.Ordered {
			got = append(got, fmt.Sprintf("%s<%v %s", o.Low, o.Strict, o.High))
		}
		slices.Sort(got)
		if want := []string{"lo<false hi", "starts<true ends"}; !slices.Equal(got, want) {
			t.Errorf("Ordered = %v, want %v", got, want)
		}
		res, err := seed.Run(context.Background(), p, sch, seed.Options{RowsPerTable: 200, Tables: map[string]int{"ord": 200}})
		if err != nil || res.RowsInserted["ord"] != 200 {
			t.Fatalf("seeded %d of 200 rows (err %v, problem %q)", res.RowsInserted["ord"], err, res.Problems["ord"])
		}
	})

	t.Run("every check constraint is listed with its expression", func(t *testing.T) {
		mustExec(t, p, `CREATE TABLE chk2 (id INTEGER PRIMARY KEY, n INTEGER, m INTEGER CHECK (m < 10),
			CONSTRAINT positive CHECK (n > 0), CONSTRAINT ordered CHECK (n <= m))`)
		sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		tbl, _ := sch.Table("chk2")
		if len(tbl.Checks) != 3 {
			t.Fatalf("checks = %+v, want 3", tbl.Checks)
		}
		byName := map[string]string{}
		for _, c := range tbl.Checks {
			byName[c.Name] = c.Expr
		}
		for name, parts := range map[string][]string{"positive": {"n", ">", "0"}, "ordered": {"n", "<=", "m"}} {
			for _, part := range parts {
				if !strings.Contains(byName[name], part) {
					t.Errorf("%s: expr %q lacks %q", name, byName[name], part)
				}
			}
		}
	})
}
