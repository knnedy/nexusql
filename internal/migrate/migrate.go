// Package migrate writes the SQL that makes one schema match another of the same database kind.
package migrate

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
)

// Script makes here match there. Deletes are the tables and columns it removes with their
// data; Skipped is what it can't do here, and why.
type Script struct {
	// Before and After run outside the transaction Statements go in.
	Before     []string `json:"before"`
	After      []string `json:"after"`
	Statements []string `json:"statements"`
	Skipped    []string `json:"skipped"`
	Deletes    []string `json:"deletes"`
}

type writer struct {
	q        db.Quoter
	d        db.EditDialect
	here     *db.Schema
	there    *db.Schema
	hm, tm   *export.Model
	out      Script
	addKeys  []string // foreign keys, once every table exists
	addIndex []string
	moved    map[string]bool // tables whose primary key changes: references into them are redone
}

// keyMoves says whether table name's primary key differs between the sides.
func (w *writer) keyMoves(name string) bool {
	h, th := table(w.here, name), table(w.there, name)
	return !slices.Equal(h.PrimaryKey, th.PrimaryKey)
}

// redo says whether key k of table name stays the same yet must be dropped and added: a
// reference whose target's key moves, or a key on a column dropped and added again.
func (w *writer) redo(name string, k *db.Key) bool {
	if k.Kind == "reference" && w.moved[k.Relation.TargetTable] && k.Relation.TargetSchema == "" {
		return true
	}
	cols := k.Columns
	switch {
	case k.Index != nil:
		cols = k.Index.Columns
	case k.Relation != nil:
		cols = k.Relation.SourceFields
	case k.Check != nil:
		return slices.ContainsFunc(table(w.here, name).Fields, func(f db.Field) bool { return w.recomputed(name, f.Name) && names(k.Check.Expr, f.Name) })
	}
	return slices.ContainsFunc(cols, func(c string) bool { return w.recomputed(name, c) })
}

// recomputed says whether column col of table name is dropped and added again: what it
// computes differs, or whether it computes at all.
func (w *writer) recomputed(name, col string) bool {
	h, th := table(w.here, name), table(w.there, name)
	x, ok := h.Field(col)
	y, there := th.Field(col)
	return ok && there && slices.Contains(db.Differs(x, y), "computes")
}

func newWriter(here, there *db.Schema, q db.Quoter, d db.EditDialect, exp db.Exporter) *writer {
	w := &writer{q: q, d: d, here: here, there: there, hm: export.Build(here, exp), tm: export.Build(there, exp)}
	w.moved = map[string]bool{}
	w.out = Script{Before: []string{}, After: []string{}, Statements: []string{}, Skipped: []string{}, Deletes: []string{}}
	return w
}

// RebuildTable makes table name of here as there has it, on a new copy of it, where the dialect
// rebuilds tables; its columns keep their names.
func RebuildTable(here, there *db.Schema, name string, q db.Quoter, d db.EditDialect, exp db.Exporter) Script {
	w := newWriter(here, there, q, d, exp)
	views := w.views(nil, []string{name})
	w.dropViews(views)
	w.rebuild(name)
	w.createViews(views)
	w.out.Before, w.out.After = []string{d.Rebuild.KeysOff}, []string{d.Rebuild.KeysOn}
	return w.out
}

// Match writes the statements that make here match there, in an order each can run in:
// views and keys that go come off first, new tables and columns go in, new keys and views last.
func Match(here, there *db.Schema, q db.Quoter, d db.EditDialect, exp db.Exporter) Script {
	w := newWriter(here, there, q, d, exp)
	var both, gone, added []string
	db.Pair(user(here.Tables), user(there.Tables), func(t db.Table) string { return t.Name }, func(name string, h, th *db.Table) {
		switch {
		case th == nil:
			gone = append(gone, name)
		case h == nil:
			added = append(added, name)
		default:
			both = append(both, name)
		}
	})
	var rebuilt []string
	for _, name := range both {
		if w.needsRebuild(name) {
			rebuilt = append(rebuilt, name)
		}
	}
	inPlace := slices.DeleteFunc(slices.Clone(both), func(n string) bool { return slices.Contains(rebuilt, n) })
	var retyped []string // tables with a column of an enum made anew
	if exp.SQL().EnumTypes {
		retyped = w.retyped()
	}
	views := w.views(both, slices.Concat(gone, rebuilt, retyped))
	w.dropViews(views)
	for _, name := range inPlace {
		if w.d.Change.DropForeignKey != "" && w.keyMoves(name) {
			w.moved[name] = true
		}
	}
	for _, refs := range []bool{true, false} { // every reference first: keys can't go while one leans on them
		for _, name := range inPlace {
			w.dropKeys(name, refs)
		}
	}
	w.dropTables(gone)
	if exp.SQL().EnumTypes {
		w.addEnums()
	}
	for _, name := range added {
		t := w.tm.Table(name)
		create, indexes, keys := export.TableStatements(w.tm, t)
		w.add(create)
		w.addIndex = append(w.addIndex, indexes...)
		w.addKeys = append(w.addKeys, keys...)
	}
	for _, name := range both {
		if slices.Contains(rebuilt, name) {
			w.rebuild(name)
		} else {
			w.columns(name)
		}
	}
	for _, name := range inPlace {
		w.addTableKeys(name)
	}
	w.add(w.addIndex...)
	w.add(w.addKeys...)
	w.createViews(views)
	if exp.SQL().EnumTypes {
		w.dropEnums()
	}
	if len(rebuilt) > 0 {
		w.out.Before, w.out.After = []string{d.Rebuild.KeysOff}, []string{d.Rebuild.KeysOn}
	}
	db.Pair(here.Tables, there.Tables, func(t db.Table) string { return t.Name }, func(name string, h, th *db.Table) {
		if !db.IsUserTable(name) && (h == nil || th == nil) {
			w.skip("%s: a migration tool's own table, left as it is", name)
		}
	})
	return w.out
}

func user(ts []db.Table) []db.Table {
	return slices.DeleteFunc(slices.Clone(ts), func(t db.Table) bool { return !db.IsUserTable(t.Name) })
}

func (w *writer) add(stmts ...string) { w.out.Statements = append(w.out.Statements, stmts...) }

func (w *writer) skip(format string, a ...any) {
	w.out.Skipped = append(w.out.Skipped, fmt.Sprintf(format, a...))
}

func table(s *db.Schema, name string) *db.Table {
	i := slices.IndexFunc(s.Tables, func(t db.Table) bool { return t.Name == name })
	return &s.Tables[i]
}

// views are the views to drop here and create from there: those that differ or are on one side,
// and those reading a table that loses or changes columns, or a view so redone, which the
// database may not let change under them.
func (w *writer) views(both, gone []string) map[string]bool { // gone: tables dropped or rebuilt
	redo := map[string]bool{}
	for _, v := range db.Compare(w.here, w.there).Views {
		redo[v.Name] = true
	}
	read := slices.Clone(gone)
	for _, name := range both {
		h, th := table(w.here, name), table(w.there, name)
		if slices.ContainsFunc(h.Fields, func(f db.Field) bool {
			i := slices.IndexFunc(th.Fields, func(o db.Field) bool { return o.Name == f.Name })
			return i < 0 || len(db.Differs(f, th.Fields[i])) > 0
		}) {
			read = append(read, name)
		}
	}
	for name := range redo {
		read = append(read, name)
	}
	for changed := true; changed; {
		changed = false
		for _, v := range w.here.Views {
			if !redo[v.Name] && slices.ContainsFunc(read, func(n string) bool { return names(v.Definition, n) }) {
				redo[v.Name], read, changed = true, append(read, v.Name), true
			}
		}
	}
	return redo
}

// names reports whether sql names name as a word, quoted or not, in any case.
func names(sql, name string) bool {
	sql, name = strings.ToLower(sql), strings.ToLower(name)
	for i := strings.Index(sql, name); i >= 0; {
		end := i + len(name)
		if (i == 0 || !word(sql[i-1])) && (end == len(sql) || !word(sql[end])) {
			return true
		}
		next := strings.Index(sql[i+1:], name)
		if next < 0 {
			return false
		}
		i += 1 + next
	}
	return false
}

func word(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 0x80
}

// dropViews drops the views redone that are here, those reading others first.
func (w *writer) dropViews(redo map[string]bool) {
	for _, v := range slices.Backward(w.hm.Views) {
		if redo[v.Name] {
			w.add(export.DropViewSQL(w.hm, v) + ";")
		}
	}
}

func (w *writer) createViews(redo map[string]bool) {
	for _, v := range w.tm.Views {
		if redo[v.Name] {
			w.add(export.ViewStatements(w.tm, v)...)
		}
	}
}

// dropKeys drops the references (refs), or else the indexes and unique keys, of table name
// that are only here or differ, before columns change; checks and primary keys stay.
func (w *writer) dropKeys(name string, refs bool) {
	h := table(w.here, name)
	db.PairKeys(db.Keys(h, w.here), db.Keys(table(w.there, name), w.there), func(x, y *db.Key) {
		if x == nil || (y != nil && x.Text == y.Text && !w.redo(name, x)) || (x.Kind == "reference") != refs {
			return
		}
		switch x.Kind {
		case "reference":
			w.add(db.DropForeignKeySQL(w.q, w.d, *h, *x.Relation))
		case "index":
			w.add(db.DropIndexSQL(w.q, w.d, *h, x.Index.Name))
		case "unique":
			k := slices.IndexFunc(h.UniqueKeys, func(k db.UniqueKey) bool { return slices.Equal(k.Columns, x.Columns) })
			sql, err := db.DropUniqueSQL(w.q, w.d, *h, h.UniqueKeys[k])
			if err != nil {
				w.skip("%s: %v", name, err)
				return
			}
			w.add(sql)
		case "primary key":
			if w.d.Change.SwapPrimaryKey && y != nil {
				return // dropped as the new one is added
			}
			action, err := db.DropPrimaryKeyAction(w.q, w.d, *h)
			if err != nil {
				w.skip("%s: %v", name, err)
				return
			}
			w.add("ALTER TABLE " + w.q.QuoteTable(*h) + " " + action + ";")
		case "check":
			sql, err := db.DropCheckSQL(w.q, w.d, *h, *x.Check)
			if err != nil {
				w.skip("%s: %v", name, err)
				return
			}
			w.add(sql)
		}
	})
}

// addTableKeys adds the references, indexes and unique keys of table name that are only there
// or differ, once its columns are in.
func (w *writer) addTableKeys(name string) {
	th := table(w.there, name)
	db.PairKeys(db.Keys(table(w.here, name), w.here), db.Keys(th, w.there), func(x, y *db.Key) {
		if y == nil || (x != nil && x.Text == y.Text && !w.redo(name, y)) {
			return
		}
		h := table(w.here, name)
		switch y.Kind {
		case "reference":
			r := w.relation(y.Relation)
			switch {
			case r == nil:
				w.skip("%s: the reference %s is into another schema", name, y.Text)
			default:
				w.addKeys = append(w.addKeys, export.ForeignKeySQL(w.tm, r))
			}
		case "index":
			t := w.tm.Table(name)
			i := slices.IndexFunc(t.Indexes, func(ix export.Index) bool { return ix.Name == y.Index.Name })
			w.addIndex = append(w.addIndex, export.IndexSQL(w.tm, t, t.Indexes[i]))
		case "unique":
			k := slices.IndexFunc(th.UniqueKeys, func(k db.UniqueKey) bool { return slices.Equal(k.Columns, y.Columns) })
			ix := name + "_" + strings.Join(y.Columns, "_") + "_key"
			if k >= 0 && !th.UniqueKeys[k].Constraint { // a constraint's index name may be the database's own
				ix = th.UniqueKeys[k].Name
			}
			w.addIndex = append(w.addIndex, db.CreateIndexSQL(w.q, *table(w.here, name), ix, y.Columns, true))
		case "primary key":
			action := db.AddPrimaryKeyAction(w.q, y.Columns)
			if w.d.Change.SwapPrimaryKey && x != nil {
				drop, _ := db.DropPrimaryKeyAction(w.q, w.d, *h)
				action = drop + ", " + action
			}
			w.addIndex = append(w.addIndex, "ALTER TABLE "+w.q.QuoteTable(*h)+" "+action+";")
		case "check":
			w.addIndex = append(w.addIndex, db.AddCheckSQL(w.q, *h, *y.Check))
		}
	})
}

// relation is r in there's model; nil for a key into another schema.
func (w *writer) relation(r *db.Relation) *export.Relation {
	t := w.tm.Table(r.SourceTable)
	if t == nil {
		return nil
	}
	for _, o := range t.Out {
		if o.ConstraintName == r.ConstraintName {
			return o
		}
	}
	return nil
}

// dropTables drops the tables only here, those pointing to others before the ones they point to.
func (w *writer) dropTables(names []string) {
	left := slices.Clone(names)
	for len(left) > 0 {
		pointed := func(name string) bool {
			return slices.ContainsFunc(w.here.Relations, func(r db.Relation) bool {
				return r.TargetTable == name && r.SourceTable != name && slices.Contains(left, r.SourceTable)
			})
		}
		i := slices.IndexFunc(left, func(n string) bool { return !pointed(n) })
		if i < 0 {
			i = 0 // a cycle: the database says which key holds it
		}
		w.add(db.DropTableSQL(w.q, *table(w.here, left[i])))
		w.out.Deletes = append(w.out.Deletes, left[i])
		left = slices.Delete(left, i, i+1)
	}
	slices.Sort(w.out.Deletes)
}

func (w *writer) addEnums() {
	for _, e := range w.tm.Enums {
		i := slices.IndexFunc(w.here.Enums, func(h db.EnumType) bool { return h.Name == e.Name })
		if i < 0 {
			w.add(export.EnumSQL(w.tm, e))
			continue
		}
		have := w.here.Enums[i].Values
		var want []string
		for _, v := range e.Values {
			want = append(want, v.Name)
		}
		switch {
		case slices.Equal(have, want):
		case kept(have, want):
			for i, v := range want {
				if slices.Contains(have, v) {
					continue
				}
				at := ""
				switch {
				case i > 0:
					at = " AFTER " + literal(want[i-1])
				case len(have) > 0:
					at = " BEFORE " + literal(have[0])
				}
				w.add("ALTER TYPE " + w.q.QuoteIdentifier(e.Name) + " ADD VALUE " + literal(v) + at + ";")
			}
		default:
			w.remakeEnum(e)
		}
	}
}

// kept says whether have's values all stay in want, in the same order.
func kept(have, want []string) bool {
	i := 0
	for _, v := range want {
		if i < len(have) && have[i] == v {
			i++
		}
	}
	return i == len(have)
}

func literal(v string) string { return "'" + strings.ReplaceAll(v, "'", "''") + "'" }

// remade says whether enum name is created anew: it loses values or they change order.
func (w *writer) remade(name string) bool {
	h := slices.IndexFunc(w.here.Enums, func(e db.EnumType) bool { return e.Name == name })
	th := slices.IndexFunc(w.there.Enums, func(e db.EnumType) bool { return e.Name == name })
	return h >= 0 && th >= 0 && !kept(w.here.Enums[h].Values, w.there.Enums[th].Values)
}

// enumOf is the enum type a column's native type names, and whether it's an array of it.
func (w *writer) enumOf(native string) (string, bool) {
	base, array := strings.CutSuffix(native, "[]")
	for _, e := range w.here.Enums {
		if base == e.Name || base == w.q.QuoteIdentifier(e.Name) {
			return e.Name, array
		}
	}
	return "", false
}

// retyped are here's tables, still there, with a column of an enum made anew.
func (w *writer) retyped() []string {
	var out []string
	for _, t := range w.here.Tables {
		there := slices.ContainsFunc(w.there.Tables, func(o db.Table) bool { return o.Name == t.Name })
		if there && slices.ContainsFunc(t.Fields, func(f db.Field) bool { e, _ := w.enumOf(f.NativeType); return e != "" && w.remade(e) }) {
			out = append(out, t.Name)
		}
	}
	return out
}

// remakeEnum creates e anew beside the old type, moves every column onto it through text, and
// drops the old one; a value no longer in e makes the run fail.
func (w *writer) remakeEnum(e *export.Enum) {
	old := "nexusql_old_" + e.Name
	w.add("ALTER TYPE "+w.q.QuoteIdentifier(e.Name)+" RENAME TO "+w.q.QuoteIdentifier(old)+";", export.EnumSQL(w.tm, e))
	for _, name := range w.retyped() {
		h, th := table(w.here, name), table(w.there, name)
		for _, f := range h.Fields {
			if en, array := w.enumOf(f.NativeType); en == e.Name {
				col := "ALTER TABLE " + w.q.QuoteTable(*h) + " ALTER COLUMN " + w.q.QuoteIdentifier(f.Name)
				typ := w.q.QuoteIdentifier(e.Name)
				if array {
					typ += "[]"
				}
				if f.DefaultValue != nil {
					w.add(col + " DROP DEFAULT;")
				}
				w.add(col + " TYPE " + typ + " USING " + w.q.QuoteIdentifier(f.Name) + "::text::" + typ + ";")
				if i := slices.IndexFunc(th.Fields, func(o db.Field) bool { return o.Name == f.Name }); i >= 0 && th.Fields[i].DefaultValue != nil && th.Fields[i].NativeType == f.NativeType {
					w.add(col + " SET DEFAULT " + *th.Fields[i].DefaultValue + ";")
				}
			}
		}
	}
	w.add("DROP TYPE " + w.q.QuoteIdentifier(old) + ";")
}

func (w *writer) dropEnums() {
	for _, e := range w.here.Enums {
		if !slices.ContainsFunc(w.there.Enums, func(t db.EnumType) bool { return t.Name == e.Name }) {
			w.add("DROP TYPE " + w.q.QuoteIdentifier(e.Name) + ";")
		}
	}
}

// columns drops, changes and adds table name's columns.
func (w *writer) columns(name string) {
	h, th := table(w.here, name), table(w.there, name)
	var drops, adds []string
	db.Pair(h.Fields, th.Fields, func(f db.Field) string { return f.Name }, func(col string, x, y *db.Field) {
		switch {
		case y == nil:
			drops = append(drops, col)
		case x == nil:
			adds = append(adds, col)
		case w.recomputed(name, col):
			drops, adds = append(drops, col), append(adds, col)
		default:
			w.change(h, *x, *y)
		}
	})
	for _, col := range drops {
		w.add(db.DropColumnSQL(w.q, *h, col))
		if f, _ := h.Field(col); f.Generated == nil { // a computed column's values come back from its formula
			w.out.Deletes = append(w.out.Deletes, name+"."+col)
		}
	}
	for _, f := range th.Fields {
		if slices.Contains(adds, f.Name) {
			w.add("ALTER TABLE " + w.q.QuoteTable(*h) + " ADD COLUMN " + export.ColumnSQL(w.tm, f) + ";")
		}
	}
}

// change alters column x of h to be as y is.
func (w *writer) change(h *db.Table, x, y db.Field) {
	differs := db.Differs(x, y)
	if len(differs) == 0 {
		return
	}
	sql := db.MatchColumnSQL(w.q, w.d, *h, x, y, export.ColumnType(w.tm, y), func(f db.Field) string { return export.ColumnSQL(w.tm, f) }, differs)
	w.add(sql...)
}

// and lists words as a sentence does: "a", "a and b", "a, b and c".
func and(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// needsRebuild reports whether table name changes in a way the dialect can only make on a new
// copy of it: a column's facts, a reference, a check, the primary key or a UNIQUE in the table.
func (w *writer) needsRebuild(name string) bool {
	if w.d.Rebuild == nil {
		return false
	}
	h, th := table(w.here, name), table(w.there, name)
	need := false
	db.Pair(h.Fields, th.Fields, func(f db.Field) string { return f.Name }, func(_ string, x, y *db.Field) {
		need = need || x != nil && y != nil && len(db.Differs(*x, *y)) > 0
	})
	db.PairKeys(db.Keys(h, w.here), db.Keys(th, w.there), func(x, y *db.Key) {
		if x != nil && y != nil && x.Text == y.Text {
			return
		}
		switch k := cmp.Or(x, y); k.Kind {
		case "index":
		case "unique": // a unique index goes in place; a UNIQUE written into the table doesn't
			need = need || x != nil && slices.ContainsFunc(h.UniqueKeys, func(u db.UniqueKey) bool { return u.Constraint && slices.Equal(u.Columns, x.Columns) })
		default:
			need = true
		}
	})
	return need
}

// rebuild replaces table name with a new copy as there has it: create it under another name,
// copy the rows of the columns both have, drop the old one, rename, then its indexes and triggers.
func (w *writer) rebuild(name string) {
	h, th, t := table(w.here, name), table(w.there, name), w.tm.Table(name)
	tmp := *t
	tmp.Name = "nexusql_new_" + name
	create, _, _ := export.TableStatements(w.tm, &tmp)
	_, indexes, _ := export.TableStatements(w.tm, t)
	var cols []string
	for _, f := range th.Fields {
		if f.Generated == nil && slices.ContainsFunc(h.Fields, func(o db.Field) bool { return o.Name == f.Name }) {
			cols = append(cols, w.q.QuoteIdentifier(f.Name))
		}
	}
	for _, f := range h.Fields {
		i := slices.IndexFunc(th.Fields, func(o db.Field) bool { return o.Name == f.Name })
		if i < 0 || f.Generated == nil && th.Fields[i].Generated != nil { // computed there: its values go
			w.out.Deletes = append(w.out.Deletes, name+"."+f.Name)
		}
	}
	list := strings.Join(cols, ", ")
	w.add(create,
		"INSERT INTO "+w.q.QuoteIdentifier(tmp.Name)+" ("+list+") SELECT "+list+" FROM "+w.q.QuoteTable(*h)+";",
		db.DropTableSQL(w.q, *h),
		"ALTER TABLE "+w.q.QuoteIdentifier(tmp.Name)+" RENAME TO "+w.q.QuoteIdentifier(name)+";")
	w.add(indexes...)
	for _, tr := range h.Triggers {
		w.add(strings.TrimRight(strings.TrimSpace(tr.SQL), ";") + ";")
	}
	for _, c := range w.d.Rebuild.KeyCheck {
		w.add(strings.ReplaceAll(c, "%s", "'"+strings.ReplaceAll(name, "'", "''")+"'"))
	}
}
