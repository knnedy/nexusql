package studio

import (
	"context"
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
	out := EditingInfo{Add: d.Add}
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

// AddColumn writes ALTER TABLE ... ADD COLUMN for spec and, when run, runs it.
func (s *Service) AddColumn(ctx context.Context, table string, spec ColumnSpec, run bool) (string, error) {
	conn, err := s.conn()
	if err != nil {
		return "", err
	}
	t, err := s.table(ctx, conn, table)
	if err != nil {
		return "", err
	}
	col, err := s.newColumn(ctx, conn, spec)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(t.Fields, func(f db.Field) bool { return strings.EqualFold(f.Name, col.Name) }) {
		return "", classed{ErrConflict, fmt.Errorf("%s already has a column named %s", t.Name, col.Name)}
	}
	sql, err := db.AddColumnSQL(conn.Impl, conn.Impl.Editing(), t, col)
	if err != nil {
		return "", invalid(err)
	}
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

// runDDL runs sql unless only previewing; the schema is read again after.
func (s *Service) runDDL(ctx context.Context, conn *db.Connection, sql string, run bool) error {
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
		return s.classify(qctx, err, invalid)
	}
	return nil
}
