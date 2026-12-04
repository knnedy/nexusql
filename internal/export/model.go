// Package export renders an introspected schema as ORM and documentation
// formats. It builds one model (names, keys, both sides of every relation)
// and each format renders it; dialects supply only type and default facts.
package export

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// Model is a schema prepared for rendering.
type Model struct {
	Dialect db.Exporter
	Tables  []*Table
	Enums   []*Enum
	Views   []*View // each after the views its query reads
}

// View is a stored query: columns to read, and the SELECT that makes them.
type View struct {
	Name       string // database name
	Ident      string
	Fields     []*Field
	Definition string
	Reads      []string // the views its query reads, by name
	// Materialized views store their rows (Postgres) and may have indexes.
	Materialized bool
	Indexes      []Index
}

type Enum struct {
	Name   string // database name
	Ident  string
	Values []EnumValue
}

type EnumValue struct {
	Name  string // database value
	Ident string
}

type Table struct {
	Name    string // database name
	Ident   string
	Fields  []*Field
	PK      []*Field // in key order
	Out, In []*Relation
	Unique  [][]*Field // unique column sets other than the primary key
	// DeclaredUnique are the schema's own sets; Unique adds those keys reference.
	DeclaredUnique [][]*Field
	Indexes        []Index
	Checks         []db.Check
	Triggers       []db.Trigger
	Collation      string // the table's own default collation (MySQL), "" for the database's
	identUsed      map[string]bool
}

type Field struct {
	db.Field
	Ident string
	Enum  *Enum
}

// Relation is one foreign key, seen from both tables.
type Relation struct {
	Name           string // set when the pair of tables has several relations
	From           *Table
	FromFields     []*Field
	To             *Table
	ToFields       []*Field
	FromIdent      string // relation field on From
	ToIdent        string // back-relation field on To
	Optional       bool   // a source column is nullable
	OneToOne       bool   // the source columns are From's primary key
	ReferencesPK   bool
	ConstraintName string
	OnDelete       db.RefAction
	OnUpdate       db.RefAction
}

// Build prepares schema for rendering, leaving out migration-tool tables.
func Build(schema *db.Schema, dialect db.Exporter) *Model {
	m := &Model{Dialect: dialect}
	enums := map[string]*Enum{}
	enumIdents := map[string]bool{}
	for _, e := range schema.Enums {
		en := &Enum{Name: e.Name, Ident: unique(ident(e.Name), enumIdents)}
		used := map[string]bool{}
		for _, v := range e.Values {
			en.Values = append(en.Values, EnumValue{Name: v, Ident: unique(ident(v), used)})
		}
		enums[e.Name] = en
		m.Enums = append(m.Enums, en)
	}

	tables := map[string]*Table{}
	tableIdents := map[string]bool{}
	for _, e := range m.Enums {
		tableIdents[e.Ident] = true // models and enums share one namespace
	}
	for _, t := range schema.Tables {
		if !db.IsUserTable(t.Name) {
			continue
		}
		tb := &Table{Name: t.Name, Ident: unique(ident(t.Name), tableIdents), identUsed: map[string]bool{}}
		for _, f := range t.Fields {
			fd := &Field{Field: f, Ident: unique(ident(f.Name), tb.identUsed), Enum: enums[string(f.Type)]}
			tb.Fields = append(tb.Fields, fd)
		}
		for _, c := range t.PrimaryKey {
			if fd := tb.field(c); fd != nil {
				tb.PK = append(tb.PK, fd)
			}
		}
		for _, cols := range t.Unique {
			var set []*Field
			for _, c := range cols {
				set = append(set, tb.field(c))
			}
			if !slices.Contains(set, nil) && !sameSet(set, tb.PK) && !tb.hasUnique(set) {
				tb.Unique = append(tb.Unique, set)
				tb.DeclaredUnique = append(tb.DeclaredUnique, set)
			}
		}
		tb.Checks, tb.Triggers, tb.Collation = t.Checks, t.Triggers, t.Collation
		for _, ix := range t.Indexes {
			if x, ok := tb.index(ix); ok {
				tb.Indexes = append(tb.Indexes, x)
			}
		}
		tables[t.Name] = tb
		m.Tables = append(m.Tables, tb)
	}

	for _, r := range schema.Relations {
		from, to := tables[r.SourceTable], tables[r.TargetTable]
		if from == nil || to == nil {
			continue
		}
		src, dst := r.SourceFields, r.TargetFields
		if len(src) == 0 {
			src, dst = []string{r.SourceField}, []string{r.TargetField}
		}
		rel := &Relation{From: from, To: to, ConstraintName: r.ConstraintName, OnDelete: r.OnDelete, OnUpdate: r.OnUpdate}
		for i := range src {
			rel.FromFields = append(rel.FromFields, from.field(src[i]))
			rel.ToFields = append(rel.ToFields, to.field(dst[i]))
		}
		if slices.Contains(rel.FromFields, nil) || slices.Contains(rel.ToFields, nil) {
			continue
		}
		rel.Optional = slices.ContainsFunc(rel.FromFields, func(f *Field) bool { return f.Nullable })
		rel.OneToOne = sameSet(rel.FromFields, from.PK)
		rel.ReferencesPK = sameSet(rel.ToFields, to.PK)
		if !rel.ReferencesPK && !to.hasUnique(rel.ToFields) {
			to.Unique = append(to.Unique, rel.ToFields)
		}
		from.Out = append(from.Out, rel)
		to.In = append(to.In, rel)
	}
	nameRelations(m)
	order, reads := viewOrder(schema.Views)
	for _, v := range order {
		vw := &View{Name: v.Name, Ident: unique(ident(v.Name), tableIdents), Definition: v.Definition, Reads: reads[v.Name], Materialized: v.Materialized}
		used := map[string]bool{}
		for _, f := range v.Fields {
			vw.Fields = append(vw.Fields, &Field{Field: f, Ident: unique(ident(f.Name), used), Enum: enums[string(f.Type)]})
		}
		for _, ix := range v.Indexes {
			if x, ok := vw.table().index(ix); ok {
				vw.Indexes = append(vw.Indexes, x)
			}
		}
		m.Views = append(m.Views, vw)
	}
	return m
}

// viewOrder sorts views by name, then moves each after the views its query names, so each
// can be created in turn; a cycle, which no database allows, keeps name order. reads maps each
// view to the names of those views.
func viewOrder(views []db.View) (order []db.View, reads map[string][]string) {
	views = slices.Clone(views)
	slices.SortFunc(views, func(a, b db.View) int { return strings.Compare(a.Name, b.Name) })
	reads = map[string][]string{}
	for _, o := range views {
		named := regexp.MustCompile(`(?i)(^|[^\w$])` + regexp.QuoteMeta(o.Name) + `([^\w$]|$)`)
		for _, v := range views {
			if v.Name != o.Name && named.MatchString(v.Definition) {
				reads[v.Name] = append(reads[v.Name], o.Name)
			}
		}
	}
	done := map[string]bool{}
	for len(order) < len(views) {
		progress := false
		for _, v := range views {
			if done[v.Name] || slices.ContainsFunc(reads[v.Name], func(o string) bool { return !done[o] }) {
				continue
			}
			order, done[v.Name], progress = append(order, v), true, true
		}
		if !progress {
			for _, v := range views {
				if !done[v.Name] {
					order, done[v.Name] = append(order, v), true
				}
			}
		}
	}
	return order, reads
}

// nameRelations gives relation fields their names, and the relations
// themselves a name wherever two tables are linked more than once.
func nameRelations(m *Model) {
	pairs := map[[2]*Table]int{}
	key := func(r *Relation) [2]*Table {
		if r.From.Ident < r.To.Ident {
			return [2]*Table{r.From, r.To}
		}
		return [2]*Table{r.To, r.From}
	}
	for _, t := range m.Tables {
		for _, r := range t.Out {
			pairs[key(r)]++
		}
	}
	for _, t := range m.Tables {
		for _, r := range t.Out {
			base := r.To.Ident
			if len(r.FromFields) == 1 {
				if s, ok := strings.CutSuffix(r.FromFields[0].Name, "_id"); ok && s != "" {
					base = ident(s)
				}
			}
			r.FromIdent = unique(base, t.identUsed)
			if pairs[key(r)] > 1 || r.From == r.To {
				r.Name = t.Ident + "_" + r.FromIdent
			}
		}
	}
	for _, t := range m.Tables {
		for _, r := range t.In {
			base := r.From.Ident
			if r.Name != "" {
				base = r.Name
			}
			r.ToIdent = unique(base, t.identUsed)
		}
	}
}

// Index is a plain index, with its database name.
type Index struct {
	Name   string
	Fields []*Field // the column parts, in order
	Parts  []IndexPart
	Unique bool   // only on a partial or expression index; plain unique sets are Table.Unique
	Where  string // a partial index's predicate, in the dialect's SQL
}

// IndexPart is one key: a column (Field) or an expression in the dialect's SQL.
type IndexPart struct {
	Field *Field
	Expr  string
	Desc  bool
}

// Plain reports an index on columns alone, ascending, over every row: what every format writes.
func (ix Index) Plain() bool {
	for _, p := range ix.Parts {
		if p.Field == nil || p.Desc {
			return false
		}
	}
	return ix.Where == "" // a Unique index always has a WHERE or an expression
}

// index maps an introspected index onto t's fields; false when a column is unknown.
func (t *Table) index(ix db.Index) (Index, bool) {
	x := Index{Name: ix.Name, Unique: ix.Unique, Where: ix.Where}
	for _, p := range ix.Parts {
		part := IndexPart{Expr: p.Expr, Desc: p.Desc}
		if p.Column != "" {
			if part.Field = t.field(p.Column); part.Field == nil {
				return Index{}, false
			}
			x.Fields = append(x.Fields, part.Field)
		}
		x.Parts = append(x.Parts, part)
	}
	return x, len(x.Parts) > 0
}

// table is v as a Table, for the index helpers tables and materialized views share.
func (v *View) table() *Table { return &Table{Name: v.Name, Fields: v.Fields, Indexes: v.Indexes} }

func (t *Table) hasUnique(set []*Field) bool {
	return slices.ContainsFunc(t.Unique, func(u []*Field) bool { return sameSet(u, set) })
}

func (t *Table) field(name string) *Field {
	for _, f := range t.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// keyOutOfOrder reports whether t's primary key lists its columns in another order than the
// table does, which formats that mark each key column cannot say.
func (t *Table) keyOutOfOrder() bool {
	last := -1
	for _, f := range t.PK {
		i := slices.Index(t.Fields, f)
		if i < last {
			return true
		}
		last = i
	}
	return false
}

func sameSet(a, b []*Field) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	for _, f := range a {
		if !slices.Contains(b, f) {
			return false
		}
	}
	return true
}

// ident turns a database name into an identifier valid in every target
// language: letters, digits and underscores, starting with a letter.
func ident(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	s := b.String()
	if s == "" || !(s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z') {
		s = "c" + s
	}
	return s
}

// unique returns base, or base with a number, not yet in used, and claims it.
func unique(base string, used map[string]bool) string {
	name := base
	for i := 2; used[name]; i++ {
		name = base + strconv.Itoa(i)
	}
	used[name] = true
	return name
}
