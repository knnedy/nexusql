package studio

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
	"github.com/knnedy/nexusql/internal/migrate"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// TableSpec is a table to create, as the schema editor sends it.
type TableSpec struct {
	Name    string       `json:"name"`
	Columns []ColumnSpec `json:"columns"`
}

// ColumnSpec is one column; Kind is a db.ColumnKind, ignored when References is set.
type ColumnSpec struct {
	Name       string      `json:"name"`
	Kind       string      `json:"kind"`
	Required   bool        `json:"required"`
	Default    DefaultSpec `json:"default"`
	Key        string      `json:"key"` // "", "primary" or "unique"
	References *RefSpec    `json:"references,omitempty"`
}

// DefaultSpec is "" or "none", "value" (Value as typed) or "now".
type DefaultSpec struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// RefSpec points at a table's key column; OnDelete is a db.RefAction.
type RefSpec struct {
	Table    string `json:"table"`
	Column   string `json:"column"`
	OnDelete string `json:"onDelete"`
}

// TypeOption is a portable kind and the type it becomes on this connection.
type TypeOption struct {
	Kind string `json:"kind"`
	Type string `json:"type"`
}

// EditingInfo is what the schema editor offers on this connection.
type EditingInfo struct {
	Types []TypeOption `json:"types"`
	Add   db.AddRules  `json:"add"`
	Drop  db.DropRules `json:"drop"`
	// Change says whether columns that exist can change in place.
	Change db.ChangeRules `json:"change"`
	// Atomic: a run of changes undoes together when one is refused.
	Atomic bool `json:"atomic"`
	// Rebuild: columns change by copying the table into its new shape, not in place.
	Rebuild bool `json:"rebuild"`
}

// ChangeSpec is what the Edit table form sends. It runs index drops, column deletes, renames,
// changes, adds, then new indexes, which name columns as the table will have them.
type ChangeSpec struct {
	DropIndexes []string           `json:"dropIndexes"` // indexes and unique keys, by name
	Renames     []RenameSpec       `json:"renames"`
	Drops       []string           `json:"drops"`
	Changes     []ColumnChangeSpec `json:"changes"`
	Adds        []ColumnSpec       `json:"adds"`
	AddIndexes  []IndexSpec        `json:"addIndexes"`
}

// IndexSpec is an index to create on Columns, in order.
type IndexSpec struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique"`
}

// ColumnChangeSpec changes a column that exists, named as it was before any rename;
// what is left out stays. Reference adds a reference or replaces the one it has.
type ColumnChangeSpec struct {
	Column        string       `json:"column"`
	Kind          string       `json:"kind,omitempty"`
	Required      *bool        `json:"required,omitempty"`
	Default       *DefaultSpec `json:"default,omitempty"`
	Reference     *RefSpec     `json:"reference,omitempty"`
	DropReference bool         `json:"dropReference,omitempty"`
}

// RenameSpec renames column From to To; the values stay.
type RenameSpec struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// TableEditing is what stands in the way of changing one table.
type TableEditing struct {
	Locked        map[string]string `json:"locked"`        // column: why it can't be deleted
	LockedIndexes map[string]string `json:"lockedIndexes"` // unique key: why it can't be dropped
	PointedToBy   []PointingKey     `json:"pointedToBy"`
}

// PointingKey is another table's key into this one: its Columns to these To columns.
type PointingKey struct {
	Table   string   `json:"table"`
	Columns []string `json:"columns"`
	To      []string `json:"to"`
}

// MaxNameLength is the longest name every dialect keeps whole (Postgres: 63 bytes).
const MaxNameLength = 63

// Editing lists the types and add-column limits of the connection's dialect.
func (s *Service) Editing() (EditingInfo, error) {
	conn, err := s.conn()
	if err != nil {
		return EditingInfo{}, err
	}
	d := conn.Impl.Editing()
	out := EditingInfo{Add: d.Add, Drop: d.Drop, Change: d.Change, Atomic: d.TransactionalDDL, Rebuild: d.Rebuild != nil}
	out.Change.Columns = d.Change.Columns || d.Rebuild != nil
	for _, k := range db.ColumnKinds {
		out.Types = append(out.Types, TypeOption{Kind: string(k), Type: d.Types[k]})
	}
	return out, nil
}

// CreateTable writes CREATE TABLE for spec and, when run, runs it; it returns the SQL.
func (s *Service) CreateTable(ctx context.Context, spec TableSpec, run bool) (string, error) {
	conn, err := s.conn()
	if err != nil {
		return "", err
	}
	name, err := checkName(spec.Name, "table")
	if err != nil {
		return "", err
	}
	sch, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return "", err
	}
	taken := slices.ContainsFunc(sch.Tables, func(t db.Table) bool { return strings.EqualFold(t.Name, name) }) ||
		slices.ContainsFunc(sch.Views, func(v db.View) bool { return strings.EqualFold(v.Name, name) })
	if taken {
		return "", classed{ErrConflict, fmt.Errorf("a table or view named %s already exists", name)}
	}
	cols := make([]db.NewColumn, 0, len(spec.Columns))
	for i, c := range spec.Columns {
		col, err := s.newColumn(ctx, conn, c)
		if err != nil {
			return "", err
		}
		if slices.ContainsFunc(cols[:i], func(o db.NewColumn) bool { return strings.EqualFold(o.Name, col.Name) }) {
			return "", invalid(fmt.Errorf("%s is named twice", col.Name))
		}
		cols = append(cols, col)
	}
	home, err := s.schemas.shown(ctx, conn)
	if err != nil {
		return "", err
	}
	sql, err := db.CreateTableSQL(conn.Impl, conn.Impl.Editing(), db.Table{Name: name, Schema: home}, cols)
	if err != nil {
		return "", invalid(err)
	}
	return sql, s.runDDL(ctx, conn, sql, run)
}

// TableEditing says which columns of table can't be deleted, and which tables point to it.
func (s *Service) TableEditing(ctx context.Context, table string) (TableEditing, error) {
	conn, err := s.conn()
	if err != nil {
		return TableEditing{}, err
	}
	t, err := s.table(ctx, conn, table)
	if err != nil {
		return TableEditing{}, err
	}
	sch, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return TableEditing{}, err
	}
	out := TableEditing{Locked: map[string]string{}, LockedIndexes: map[string]string{}, PointedToBy: pointing(sch.Relations, t.Name)}
	rels := slices.Concat(sch.Relations, sch.Outside)
	for _, k := range t.UniqueKeys {
		if why := uniqueLocked(conn.Impl.Editing(), t, k, sch.Relations); why != "" {
			out.LockedIndexes[k.Name] = why
		}
	}
	for _, f := range t.Fields {
		if why := db.DropBlocked(conn.Impl.Editing(), t, f.Name, rels); why != "" {
			out.Locked[f.Name] = why
		}
	}
	return out, nil
}

// pointing lists the keys of other tables into table.
func pointing(rels []db.Relation, table string) []PointingKey {
	out := []PointingKey{}
	for _, r := range rels {
		if r.TargetSchema == "" && r.TargetTable == table && r.SourceTable != table {
			out = append(out, PointingKey{Table: r.SourceTable, Columns: r.SourceFields, To: r.TargetFields})
		}
	}
	return out
}

// AlterTable writes the changes to table and, when run, runs them; it returns the SQL.
func (s *Service) AlterTable(ctx context.Context, table string, spec ChangeSpec, run bool) (string, error) {
	if len(spec.DropIndexes)+len(spec.Renames)+len(spec.Drops)+len(spec.Changes)+len(spec.Adds)+len(spec.AddIndexes) == 0 {
		return "", invalid(fmt.Errorf("nothing to change"))
	}
	conn, err := s.conn()
	if err != nil {
		return "", err
	}
	t, err := s.table(ctx, conn, table)
	if err != nil {
		return "", err
	}
	sch, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return "", err
	}
	d := conn.Impl.Editing()
	rels := slices.Concat(sch.Relations, sch.Outside)
	stmts, freed, err := dropIndexes(conn.Impl, d, t, spec.DropIndexes, sch.Relations)
	if err != nil {
		return "", err
	}
	dropped := map[string]bool{}
	for _, name := range spec.Drops {
		f, err := field(t, name)
		if err != nil {
			return "", err
		}
		if dropped[f.Name] {
			return "", invalid(fmt.Errorf("%s is deleted twice", f.Name))
		}
		if why := db.DropBlocked(d, freed, f.Name, rels); why != "" {
			return "", classed{ErrConflict, fmt.Errorf("can't delete %s: %s", f.Name, why)}
		}
		dropped[f.Name] = true
		stmts = append(stmts, db.DropColumnSQL(conn.Impl, t, f.Name))
	}
	mark := len(stmts) // a rebuild goes here: after the deletes, before the renames
	if len(dropped) == len(t.Fields) {
		return "", invalid(fmt.Errorf("%s must keep at least one of its columns", t.Name))
	}
	renamed := map[string]string{} // old name: new name
	for _, r := range spec.Renames {
		f, err := field(t, r.From)
		if err != nil {
			return "", err
		}
		to, err := checkName(r.To, "column")
		if err != nil {
			return "", err
		}
		switch {
		case renamed[f.Name] != "":
			return "", invalid(fmt.Errorf("%s is renamed twice", f.Name))
		case dropped[f.Name]:
			return "", invalid(fmt.Errorf("%s is both renamed and deleted", f.Name))
		}
		renamed[f.Name] = to
		if o := slices.IndexFunc(t.Fields, func(o db.Field) bool { return o.Name != f.Name && !dropped[o.Name] && strings.EqualFold(o.Name, to) }); o >= 0 {
			return "", classed{ErrConflict, fmt.Errorf("%s already has a column named %s", t.Name, t.Fields[o].Name)}
		}
		if to != f.Name {
			stmts = append(stmts, db.RenameColumnSQL(conn.Impl, t, f.Name, to))
		}
	}
	changes, err := s.columnChanges(ctx, conn, t, spec.Changes, dropped, renamed, slices.Concat(sch.Relations, sch.Outside))
	if err != nil {
		return "", err
	}
	stmts = append(stmts, changes...)
	var added []string
	for _, c := range spec.Adds {
		col, err := s.newColumn(ctx, conn, c)
		if err != nil {
			return "", err
		}
		if o := slices.IndexFunc(t.Fields, func(o db.Field) bool { return !dropped[o.Name] && strings.EqualFold(o.Name, col.Name) }); o >= 0 && renamed[t.Fields[o].Name] == "" {
			return "", classed{ErrConflict, fmt.Errorf("%s already has a column named %s", t.Name, t.Fields[o].Name)}
		}
		sql, err := db.AddColumnSQL(conn.Impl, d, t, col)
		if err != nil {
			return "", invalid(err)
		}
		added = append(added, col.Name)
		stmts = append(stmts, sql)
	}
	if err := oneEach(t, dropped, renamed, added); err != nil {
		return "", err
	}
	created, err := createIndexes(conn.Impl, sch, t, spec.AddIndexes, spec.DropIndexes, finalColumns(t, dropped, renamed, added))
	if err != nil {
		return "", err
	}
	stmts = append(stmts, created...)
	rebuild := len(spec.Changes) > 0 && !d.Change.Columns && d.Rebuild != nil
	if rebuild { // renames run in place after it, so the database rewrites views and indexes
		before, after, err := s.rebuildShapes(ctx, conn, sch, freed, spec)
		if err != nil {
			return "", err
		}
		exp, err := db.ExporterFor(conn.Kind)
		if err != nil {
			return "", invalid(err)
		}
		sc := migrate.RebuildTable(before, after, t.Name, conn.Impl, d, exp)
		stmts = slices.Concat(sc.Before, []string{"BEGIN;"}, stmts[:mark], sc.Statements, stmts[mark:], []string{"COMMIT;"}, sc.After)
	}
	if len(stmts) == 0 {
		return "", invalid(fmt.Errorf("nothing to change"))
	}
	atomic := d.TransactionalDDL && len(stmts) > 1
	if atomic && !rebuild {
		stmts = slices.Concat([]string{"BEGIN;"}, stmts, []string{"COMMIT;"})
	}
	sql := strings.Join(stmts, "\n")
	return sql, s.runChanges(ctx, conn, sql, run, len(stmts), atomic)
}

// columnChanges writes the changes to t's existing columns, under their names after renames:
// a reference goes first, the type, required and default next, a new reference last.
func (s *Service) columnChanges(ctx context.Context, conn *db.Connection, t db.Table, specs []ColumnChangeSpec, dropped map[string]bool, renamed map[string]string, rels []db.Relation) ([]string, error) {
	d := conn.Impl.Editing()
	changed := map[string]bool{}
	type item struct {
		c   ColumnChangeSpec
		f   db.Field
		own int // its reference in rels, or -1
		ref *db.Reference
	}
	var items []item
	for _, c := range specs {
		f, err := field(t, c.Column)
		if err != nil {
			return nil, err
		}
		own := slices.IndexFunc(rels, func(r db.Relation) bool { return r.SourceTable == t.Name && slices.Contains(r.SourceFields, f.Name) })
		switch {
		case c.Kind == "" && c.Required == nil && c.Default == nil && c.Reference == nil && !c.DropReference:
			return nil, invalid(fmt.Errorf("nothing to change in %s", f.Name))
		case changed[f.Name]:
			return nil, invalid(fmt.Errorf("%s is changed twice", f.Name))
		case dropped[f.Name]:
			return nil, invalid(fmt.Errorf("%s is both changed and deleted", f.Name))
		case c.Reference != nil && c.DropReference:
			return nil, invalid(fmt.Errorf("%s: either set a reference or drop it", f.Name))
		case c.DropReference && own < 0:
			return nil, invalid(fmt.Errorf("%s doesn't reference another table", f.Name))
		case (c.Reference != nil || c.DropReference) && own >= 0 && len(rels[own].SourceFields) > 1:
			return nil, classed{ErrConflict, fmt.Errorf("%s is part of a key over several columns, which can't change here", f.Name)}
		case c.Kind != "" && (own >= 0 || c.Reference != nil):
			return nil, classed{ErrConflict, fmt.Errorf("%s takes the type of the key it references", f.Name)}
		case c.Kind != "" && slices.ContainsFunc(rels, func(r db.Relation) bool {
			return r.TargetSchema == "" && r.TargetTable == t.Name && r.SourceTable != t.Name && slices.Contains(r.TargetFields, f.Name)
		}):
			return nil, classed{ErrConflict, fmt.Errorf("other tables' keys point to %s, so its type must stay theirs", f.Name)}
		}
		changed[f.Name] = true
		var ref *db.Reference
		if c.Reference != nil {
			if ref, err = s.reference(ctx, conn, f.Name, c.Reference); err != nil {
				return nil, err
			}
			required := !f.Nullable
			if c.Required != nil {
				required = *c.Required
			}
			if ref.OnDelete == db.SetNull && required {
				return nil, invalid(fmt.Errorf("%s: a required column cannot be set to null when its row is deleted", f.Name))
			}
		}
		items = append(items, item{c, f, own, ref})
	}
	switch {
	case len(items) > 0 && !d.Change.Columns && d.Rebuild != nil:
		return nil, nil // the table is rebuilt in its new shape instead
	case len(items) > 0 && !d.Change.Columns:
		return nil, classed{ErrConflict, fmt.Errorf("%s: this database can't change a column in place", items[0].f.Name)}
	}
	var stmts []string
	var whole func(db.Field) string
	for _, it := range items {
		c, f, own, ref := it.c, it.f, it.own, it.ref
		var err error
		if to := renamed[f.Name]; to != "" {
			f.Name = to
		}
		if own >= 0 && (c.DropReference || ref != nil) {
			stmts = append(stmts, db.DropForeignKeySQL(conn.Impl, d, t, rels[own]))
		}
		ch := db.ColumnChange{Field: f, Required: c.Required}
		if c.Kind != "" {
			k := db.ColumnKind(c.Kind)
			ch.Kind = &k
		}
		if c.Default != nil {
			def, err := newDefault(f.Name, *c.Default)
			if err != nil {
				return nil, err
			}
			ch.Default = &def
		}
		if whole == nil && d.Change.WholeColumn {
			if whole, err = s.columnWriter(ctx, conn); err != nil {
				return nil, err
			}
		}
		sql, err := db.ChangeColumnSQL(conn.Impl, d, t, ch, whole)
		if err != nil {
			return nil, invalid(err)
		}
		stmts = append(stmts, sql...)
		if ref != nil {
			stmts = append(stmts, db.AddForeignKeySQL(conn.Impl, t, f.Name, ref))
		}
	}
	return stmts, nil
}

// columnWriter restates a column as the SQL export writes it, for dialects that change whole columns.
func (s *Service) columnWriter(ctx context.Context, conn *db.Connection) (func(db.Field) string, error) {
	sch, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return nil, err
	}
	dialect, err := db.ExporterFor(conn.Kind)
	if err != nil {
		return nil, invalid(err)
	}
	m := export.Build(sch, dialect)
	return func(f db.Field) string { return export.ColumnSQL(m, f) }, nil
}

// dropIndexes writes the drops of t's indexes and unique keys named, and returns t without them,
// so the columns they held can be deleted where the dialect refuses indexed ones.
func dropIndexes(q db.Quoter, d db.EditDialect, t db.Table, names []string, rels []db.Relation) ([]string, db.Table, error) {
	var stmts []string
	gone := map[string]bool{}
	for _, name := range names {
		if gone[name] {
			return nil, t, invalid(fmt.Errorf("index %s is dropped twice", name))
		}
		gone[name] = true
		if slices.ContainsFunc(t.Indexes, func(ix db.Index) bool { return ix.Name == name }) {
			stmts = append(stmts, db.DropIndexSQL(q, d, t, name))
			continue
		}
		k := slices.IndexFunc(t.UniqueKeys, func(k db.UniqueKey) bool { return k.Name == name })
		if k < 0 {
			return nil, t, invalid(fmt.Errorf("%s has no index named %s", t.Name, name))
		}
		if why := uniqueLocked(d, t, t.UniqueKeys[k], rels); why != "" {
			return nil, t, classed{ErrConflict, fmt.Errorf("can't drop %s: %s", name, why)}
		}
		sql, err := db.DropUniqueSQL(q, d, t, t.UniqueKeys[k])
		if err != nil {
			return nil, t, invalid(err)
		}
		stmts = append(stmts, sql)
	}
	freed := t
	freed.Indexes = slices.DeleteFunc(slices.Clone(t.Indexes), func(ix db.Index) bool { return gone[ix.Name] })
	freed.Unique, freed.UniqueKeys = nil, nil
	for _, k := range t.UniqueKeys {
		if !gone[k.Name] {
			freed.Unique = append(freed.Unique, k.Columns)
			freed.UniqueKeys = append(freed.UniqueKeys, k)
		}
	}
	return stmts, freed, nil
}

// uniqueLocked says why t's unique key k can't be dropped: other tables point to it, or the
// dialect can't drop a UNIQUE declared on the table.
func uniqueLocked(d db.EditDialect, t db.Table, k db.UniqueKey, rels []db.Relation) string {
	var from []string
	for _, r := range rels {
		if r.TargetSchema == "" && r.TargetTable == t.Name && slices.Equal(r.TargetFields, k.Columns) && !slices.Contains(from, r.SourceTable) {
			from = append(from, r.SourceTable)
		}
	}
	switch {
	case len(from) == 1:
		return from[0] + " points to it."
	case len(from) > 1:
		return strings.Join(from, ", ") + " point to it."
	case k.Constraint && d.Change.DropUniqueConstraint == "":
		return "This database can't remove a UNIQUE written into the table without rebuilding it."
	}
	return ""
}

// finalColumns are t's column names once the changes ran.
func finalColumns(t db.Table, dropped map[string]bool, renamed map[string]string, added []string) []string {
	var out []string
	for _, f := range t.Fields {
		switch {
		case dropped[f.Name]:
		case renamed[f.Name] != "":
			out = append(out, renamed[f.Name])
		default:
			out = append(out, f.Name)
		}
	}
	return append(out, added...)
}

// createIndexes writes the new indexes on cols, t's columns once the changes ran; a name must not
// be another index's or unique key's in the schema, unless that one is dropped here.
func createIndexes(q db.Quoter, sch *db.Schema, t db.Table, specs []IndexSpec, dropping []string, cols []string) ([]string, error) {
	taken := func(name string) bool {
		for _, o := range sch.Tables {
			for _, ix := range o.Indexes {
				if strings.EqualFold(ix.Name, name) && !(o.Name == t.Name && slices.Contains(dropping, ix.Name)) {
					return true
				}
			}
			for _, k := range o.UniqueKeys {
				if strings.EqualFold(k.Name, name) && !(o.Name == t.Name && slices.Contains(dropping, k.Name)) {
					return true
				}
			}
		}
		return false
	}
	var stmts, names []string
	for _, ix := range specs {
		name, err := checkName(ix.Name, "index")
		if err != nil {
			return nil, err
		}
		switch {
		case len(ix.Columns) == 0:
			return nil, invalid(fmt.Errorf("index %s needs at least one column", name))
		case slices.ContainsFunc(names, func(o string) bool { return strings.EqualFold(o, name) }):
			return nil, invalid(fmt.Errorf("two indexes named %s", name))
		case taken(name):
			return nil, classed{ErrConflict, fmt.Errorf("an index named %s already exists", name)}
		}
		for i, c := range ix.Columns {
			if !slices.Contains(cols, c) {
				return nil, invalid(fmt.Errorf("index %s: %s will have no column %s", name, t.Name, c))
			}
			if slices.Contains(ix.Columns[:i], c) {
				return nil, invalid(fmt.Errorf("index %s names %s twice", name, c))
			}
		}
		names = append(names, name)
		stmts = append(stmts, db.CreateIndexSQL(q, t, name, ix.Columns, ix.Unique))
	}
	return stmts, nil
}

// oneEach refuses a table left with two columns of one name, ignoring case.
func oneEach(t db.Table, dropped map[string]bool, renamed map[string]string, added []string) error {
	var names []string
	for _, f := range t.Fields {
		switch {
		case dropped[f.Name]:
		case renamed[f.Name] != "":
			names = append(names, renamed[f.Name])
		default:
			names = append(names, f.Name)
		}
	}
	names = append(names, added...)
	for i, n := range names {
		if slices.ContainsFunc(names[:i], func(o string) bool { return strings.EqualFold(o, n) }) {
			return classed{ErrConflict, fmt.Errorf("%s would have two columns named %s", t.Name, n)}
		}
	}
	return nil
}

// DropTable writes DROP TABLE for table and, when run, runs it; refused while other tables point to it.
func (s *Service) DropTable(ctx context.Context, table string, run bool) (string, error) {
	conn, err := s.conn()
	if err != nil {
		return "", err
	}
	t, err := s.table(ctx, conn, table)
	if err != nil {
		return "", err
	}
	sch, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return "", err
	}
	if keys := pointing(sch.Relations, t.Name); len(keys) > 0 {
		var from []string
		for _, k := range keys {
			if !slices.Contains(from, k.Table) {
				from = append(from, k.Table)
			}
		}
		verb := "points"
		if len(from) > 1 {
			verb = "point"
		}
		return "", classed{ErrConflict, fmt.Errorf("%s %s to %s; delete those references first", strings.Join(from, ", "), verb, t.Name)}
	}
	sql := db.DropTableSQL(conn.Impl, t)
	return sql, s.runDDL(ctx, conn, sql, run)
}

// newColumn checks spec's name and resolves its reference against the schema.
func (s *Service) newColumn(ctx context.Context, conn *db.Connection, spec ColumnSpec) (db.NewColumn, error) {
	name, err := checkName(spec.Name, "column")
	if err != nil {
		return db.NewColumn{}, err
	}
	def, err := newDefault(name, spec.Default)
	if err != nil {
		return db.NewColumn{}, err
	}
	col := db.NewColumn{Name: name, Kind: db.ColumnKind(spec.Kind), Required: spec.Required, Default: def, Key: db.ColumnKey(spec.Key)}
	if spec.References != nil {
		if col.References, err = s.reference(ctx, conn, name, spec.References); err != nil {
			return db.NewColumn{}, err
		}
	}
	return col, nil
}

// newDefault reads a default as the form sends it.
func newDefault(col string, spec DefaultSpec) (db.NewDefault, error) {
	switch spec.Kind {
	case "", "none":
		return db.NewDefault{}, nil
	case "now":
		return db.NewDefault{Now: true}, nil
	case "value":
		v := spec.Value
		return db.NewDefault{Value: &v}, nil
	}
	return db.NewDefault{}, invalid(fmt.Errorf("%s: unknown default %q", col, spec.Kind))
}

// reference resolves r against the schema: a column that is a key on its own.
func (s *Service) reference(ctx context.Context, conn *db.Connection, col string, r *RefSpec) (*db.Reference, error) {
	t, err := s.table(ctx, conn, r.Table)
	if err != nil {
		return nil, err
	}
	f, err := field(t, r.Column)
	if err != nil {
		return nil, err
	}
	single := []string{f.Name}
	if !slices.Equal(t.PrimaryKey, single) && !slices.ContainsFunc(t.Unique, func(u []string) bool { return slices.Equal(u, single) }) {
		return nil, invalid(fmt.Errorf("%s: %s.%s is not a key on its own, so nothing can reference it", col, t.Name, f.Name))
	}
	switch db.RefAction(r.OnDelete) {
	case "", db.NoAction, db.Restrict, db.Cascade, db.SetNull:
	default:
		return nil, invalid(fmt.Errorf("%s: unknown on delete rule %q", col, r.OnDelete))
	}
	return &db.Reference{Table: t, Field: f, OnDelete: db.RefAction(r.OnDelete)}, nil
}

// checkName trims name and refuses what no dialect keeps: nothing, too long, control characters.
func checkName(name, what string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", invalid(fmt.Errorf("a %s needs a name", what))
	case utf8.RuneCountInString(name) > MaxNameLength:
		return "", invalid(fmt.Errorf("%s: names are at most %d characters", name, MaxNameLength))
	case strings.ContainsFunc(name, unicode.IsControl):
		return "", invalid(fmt.Errorf("a %s name cannot hold a control character", what))
	}
	return name, nil
}

// runDDL runs one statement of sql unless only previewing.
func (s *Service) runDDL(ctx context.Context, conn *db.Connection, sql string, run bool) error {
	return s.runChanges(ctx, conn, sql, run, 1, false)
}

// runChanges runs the n statements of sql unless only previewing; the schema is read again after.
// A refusal says which ran: none when atomic (BEGIN ... COMMIT), else those before it.
func (s *Service) runChanges(ctx context.Context, conn *db.Connection, sql string, run bool, n int, atomic bool) error {
	if !run {
		return nil
	}
	if s.access.is(conn) {
		return errReadOnly
	}
	schema, err := s.schemas.console(ctx, conn)
	if err != nil {
		return err
	}
	qctx, cancel := s.bounded(ctx)
	defer cancel()
	_, err = conn.Impl.ExecuteScript(qctx, sqlscan.Split(sql, conn.Impl.Syntax()), db.ScriptOptions{Schema: schema})
	s.schemas.invalidate()
	if err != nil {
		return s.classify(qctx, partly(err, n, atomic), invalid)
	}
	return nil
}

// partly words a refusal in a run of n changes by what it left done.
func partly(err error, n int, atomic bool) error {
	var se *db.StatementError
	if n < 2 || !errors.As(err, &se) {
		return err
	}
	if atomic || se.Index == 0 {
		return fmt.Errorf("nothing was changed: %w", se.Err)
	}
	return fmt.Errorf("%d of %d changes ran, then: %w", se.Index, n, se.Err)
}
