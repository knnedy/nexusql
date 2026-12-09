package db

import (
	"cmp"
	"slices"
	"strings"
)

// Side says where something is: only here (the open project), only there (the other), or
// in both but differently.
type Side string

const (
	Here  Side = "here"
	There Side = "there"
	Both  Side = "both"
)

// SchemaDiff is what differs between two schemas, by name; what matches is left out.
type SchemaDiff struct {
	Tables []TableDiff `json:"tables"`
	Views  []NamedDiff `json:"views"`
	Enums  []NamedDiff `json:"enums"`
}

// TableDiff is a table on one side only, or the columns and keys that differ on both.
type TableDiff struct {
	Name    string       `json:"name"`
	Side    Side         `json:"side"`
	Columns []ColumnDiff `json:"columns,omitempty"`
	Keys    []KeyDiff    `json:"keys,omitempty"`
}

// ColumnDiff is a column on one side only, or both sides' facts and which of them differ.
type ColumnDiff struct {
	Name    string       `json:"name"`
	Side    Side         `json:"side"`
	Here    *ColumnFacts `json:"here,omitempty"`
	There   *ColumnFacts `json:"there,omitempty"`
	Differs []string     `json:"differs,omitempty"` // type, required, default, computes
}

// ColumnFacts are what Compare reads of a column.
type ColumnFacts struct {
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
	Default  string `json:"default,omitempty"`
	Computes string `json:"computes,omitempty"`
}

// KeyDiff is a key as text: primary key, unique, reference, index or check. Indexes, unique
// keys and checks match by shape, since environments name them their own way; a reference
// matches by its columns, so where it points or what a delete does can differ.
type KeyDiff struct {
	Kind  string `json:"kind"`
	Side  Side   `json:"side"`
	Here  string `json:"here,omitempty"`
	There string `json:"there,omitempty"`
}

// NamedDiff is a view or enum on one side only, or both sides' text when it differs.
type NamedDiff struct {
	Name  string `json:"name"`
	Side  Side   `json:"side"`
	Here  string `json:"here,omitempty"`
	There string `json:"there,omitempty"`
}

// Compare lists what differs between here and there. Column order, comments and sequences
// are not compared; types match regardless of case.
func Compare(here, there *Schema) SchemaDiff {
	out := SchemaDiff{Tables: []TableDiff{}, Views: []NamedDiff{}, Enums: []NamedDiff{}}
	Pair(here.Tables, there.Tables, func(t Table) string { return t.Name }, func(name string, h, th *Table) {
		switch {
		case th == nil:
			out.Tables = append(out.Tables, TableDiff{Name: name, Side: Here})
		case h == nil:
			out.Tables = append(out.Tables, TableDiff{Name: name, Side: There})
		default:
			d := TableDiff{Name: name, Side: Both, Columns: columns(h, th), Keys: keys(Keys(h, here), Keys(th, there))}
			if len(d.Columns)+len(d.Keys) > 0 {
				out.Tables = append(out.Tables, d)
			}
		}
	})
	out.Views = named(here.Views, there.Views, func(v View) (string, string) { return v.Name, v.Definition })
	out.Enums = named(here.Enums, there.Enums, func(e EnumType) (string, string) { return e.Name, strings.Join(e.Values, ", ") })
	return out
}

// Pair calls fn once per name on either side, in name order, with nil for a missing side.
func Pair[T any](a, b []T, name func(T) string, fn func(name string, x, y *T)) {
	var names []string
	find := func(list []T, n string) *T {
		if i := slices.IndexFunc(list, func(x T) bool { return name(x) == n }); i >= 0 {
			return &list[i]
		}
		return nil
	}
	for _, x := range slices.Concat(a, b) {
		if n := name(x); !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	for _, n := range names {
		fn(n, find(a, n), find(b, n))
	}
}

func named[T any](a, b []T, read func(T) (string, string)) []NamedDiff {
	out := []NamedDiff{}
	Pair(a, b, func(x T) string { n, _ := read(x); return n }, func(name string, x, y *T) {
		switch {
		case y == nil:
			_, text := read(*x)
			out = append(out, NamedDiff{Name: name, Side: Here, Here: text})
		case x == nil:
			_, text := read(*y)
			out = append(out, NamedDiff{Name: name, Side: There, There: text})
		default:
			_, h := read(*x)
			_, th := read(*y)
			if h != th {
				out = append(out, NamedDiff{Name: name, Side: Both, Here: h, There: th})
			}
		}
	})
	return out
}

func facts(f Field) *ColumnFacts {
	c := &ColumnFacts{Type: f.NativeType, Required: !f.Nullable}
	if f.DefaultValue != nil {
		c.Default = *f.DefaultValue
	}
	if f.Generated != nil {
		c.Computes = f.Generated.Expr
	}
	return c
}

// Differs names what differs between two columns: type, required, default, computes.
func Differs(x, y Field) []string {
	a, b := facts(x), facts(y)
	var differs []string
	for _, d := range []struct {
		what string
		same bool
	}{
		{"type", strings.EqualFold(a.Type, b.Type)},
		{"required", a.Required == b.Required},
		{"default", a.Default == b.Default},
		{"computes", a.Computes == b.Computes},
	} {
		if !d.same {
			differs = append(differs, d.what)
		}
	}
	return differs
}

func columns(h, th *Table) []ColumnDiff {
	var out []ColumnDiff
	Pair(h.Fields, th.Fields, func(f Field) string { return f.Name }, func(name string, x, y *Field) {
		switch {
		case y == nil:
			out = append(out, ColumnDiff{Name: name, Side: Here, Here: facts(*x)})
		case x == nil:
			out = append(out, ColumnDiff{Name: name, Side: There, There: facts(*y)})
		default:
			if differs := Differs(*x, *y); len(differs) > 0 {
				out = append(out, ColumnDiff{Name: name, Side: Both, Here: facts(*x), There: facts(*y), Differs: differs})
			}
		}
	})
	return out
}

// Key is one of a table's keys: its kind, what it matches by on the other side, how it
// reads, and the key itself (one of Columns for primary and unique, Index, Relation, Check).
type Key struct {
	Kind, Match, Text string
	Columns           []string
	Index             *Index
	Relation          *Relation
	Check             *Check
}

var keyKinds = []string{"primary key", "unique", "reference", "index", "check"}

func list(cols []string) string { return "(" + strings.Join(cols, ", ") + ")" }

// Keys are t's keys in s, as Compare matches them.
func Keys(t *Table, s *Schema) []Key {
	var out []Key
	if len(t.PrimaryKey) > 0 {
		out = append(out, Key{Kind: "primary key", Text: list(t.PrimaryKey), Columns: t.PrimaryKey})
	}
	for _, u := range t.Unique {
		out = append(out, Key{Kind: "unique", Match: list(u), Text: list(u), Columns: u})
	}
	for i, r := range slices.Concat(s.Relations, s.Outside) {
		if r.SourceTable != t.Name {
			continue
		}
		target := r.TargetTable
		if r.TargetSchema != "" {
			target = r.TargetSchema + "." + target
		}
		text := list(r.SourceFields) + " → " + target + " " + list(r.TargetFields)
		if r.OnDelete != "" && r.OnDelete != "NO ACTION" {
			text += " on delete " + strings.ToLower(string(r.OnDelete))
		}
		out = append(out, Key{Kind: "reference", Match: list(r.SourceFields), Text: text, Relation: &slices.Concat(s.Relations, s.Outside)[i]})
	}
	for i, ix := range t.Indexes {
		parts := make([]string, len(ix.Parts))
		for i, p := range ix.Parts {
			parts[i] = cmp.Or(p.Column, p.Expr)
			if p.Desc {
				parts[i] += " DESC"
			}
		}
		text := list(parts)
		if ix.Unique {
			text = "unique " + text
		}
		if ix.Where != "" {
			text += " where " + ix.Where
		}
		out = append(out, Key{Kind: "index", Match: text, Text: text, Index: &t.Indexes[i]})
	}
	for i, c := range t.Checks {
		out = append(out, Key{Kind: "check", Match: c.Expr, Text: c.Expr, Check: &t.Checks[i]})
	}
	return out
}

// PairKeys calls fn once per key on either side, matched by kind and shape, nil for a missing side.
func PairKeys(here, there []Key, fn func(x, y *Key)) {
	Pair(here, there, func(k Key) string { return k.Kind + "\x00" + k.Match }, func(_ string, x, y *Key) { fn(x, y) })
}

func keys(here, there []Key) []KeyDiff {
	var out []KeyDiff
	PairKeys(here, there, func(x, y *Key) {
		switch {
		case y == nil:
			out = append(out, KeyDiff{Kind: x.Kind, Side: Here, Here: x.Text})
		case x == nil:
			out = append(out, KeyDiff{Kind: y.Kind, Side: There, There: y.Text})
		case x.Text != y.Text:
			out = append(out, KeyDiff{Kind: x.Kind, Side: Both, Here: x.Text, There: y.Text})
		}
	})
	slices.SortStableFunc(out, func(a, b KeyDiff) int {
		return cmp.Compare(slices.Index(keyKinds, a.Kind), slices.Index(keyKinds, b.Kind))
	})
	return out
}
