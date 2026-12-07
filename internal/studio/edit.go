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
	// Atomic: a run of changes undoes together when one is refused.
	Atomic bool `json:"atomic"`
}

// ChangeSpec is what the Edit table form sends; it runs deletes, then renames, then adds.
type ChangeSpec struct {
	Renames []RenameSpec `json:"renames"`
	Drops   []string     `json:"drops"`
	Adds    []ColumnSpec `json:"adds"`
}

// RenameSpec renames column From to To; the values stay.
type RenameSpec struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// TableEditing is what stands in the way of changing one table.
type TableEditing struct {
	Locked      map[string]string `json:"locked"` // column: why it can't be deleted
	PointedToBy []PointingKey     `json:"pointedToBy"`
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
	out := EditingInfo{Add: d.Add, Drop: d.Drop, Atomic: d.TransactionalDDL}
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
	out := TableEditing{Locked: map[string]string{}, PointedToBy: pointing(sch.Relations, t.Name)}
	rels := slices.Concat(sch.Relations, sch.Outside)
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
	if len(spec.Renames)+len(spec.Drops)+len(spec.Adds) == 0 {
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
	var stmts []string
	dropped := map[string]bool{}
	for _, name := range spec.Drops {
		f, err := field(t, name)
		if err != nil {
			return "", err
		}
		if dropped[f.Name] {
			return "", invalid(fmt.Errorf("%s is deleted twice", f.Name))
		}
		if why := db.DropBlocked(d, t, f.Name, rels); why != "" {
			return "", classed{ErrConflict, fmt.Errorf("can't delete %s: %s", f.Name, why)}
		}
		dropped[f.Name] = true
		stmts = append(stmts, db.DropColumnSQL(conn.Impl, t, f.Name))
	}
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
	if len(stmts) == 0 {
		return "", invalid(fmt.Errorf("nothing to change"))
	}
	atomic := d.TransactionalDDL && len(stmts) > 1
	if atomic {
		stmts = slices.Concat([]string{"BEGIN;"}, stmts, []string{"COMMIT;"})
	}
	sql := strings.Join(stmts, "\n")
	return sql, s.runChanges(ctx, conn, sql, run, len(stmts), atomic)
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
	col := db.NewColumn{Name: name, Kind: db.ColumnKind(spec.Kind), Required: spec.Required, Key: db.ColumnKey(spec.Key)}
	switch spec.Default.Kind {
	case "", "none":
	case "now":
		col.Default.Now = true
	case "value":
		v := spec.Default.Value
		col.Default.Value = &v
	default:
		return db.NewColumn{}, invalid(fmt.Errorf("%s: unknown default %q", name, spec.Default.Kind))
	}
	if r := spec.References; r != nil {
		t, err := s.table(ctx, conn, r.Table)
		if err != nil {
			return db.NewColumn{}, err
		}
		f, err := field(t, r.Column)
		if err != nil {
			return db.NewColumn{}, err
		}
		single := []string{f.Name}
		if !slices.Equal(t.PrimaryKey, single) && !slices.ContainsFunc(t.Unique, func(u []string) bool { return slices.Equal(u, single) }) {
			return db.NewColumn{}, invalid(fmt.Errorf("%s: %s.%s is not a key on its own, so nothing can reference it", name, t.Name, f.Name))
		}
		col.References = &db.Reference{Table: t, Field: f, OnDelete: db.RefAction(r.OnDelete)}
	}
	return col, nil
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
