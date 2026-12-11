package studio

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/knnedy/nexusql/internal/db"
)

// schemaCache holds the active connection's chosen schema, the only source of identifiers that
// may reach a provider. A new connection picks its schema afresh.
type schemaCache struct {
	mu     sync.Mutex
	conn   *db.Connection
	schema *db.Schema
	active string // "" until picked
}

// SchemaList is what the connection can show, and which schema is shown.
type SchemaList struct {
	Schemas []db.SchemaName `json:"schemas"` // nil: one schema per connection
	Active  string          `json:"active"`
}

// forConn starts over for a connection other than the cached one. Callers hold mu.
func (c *schemaCache) forConn(conn *db.Connection) {
	if c.conn != conn {
		c.conn, c.schema, c.active = conn, nil, ""
	}
}

// pick opens on the schema the connection names, else as openingSchema says. Callers hold mu.
func (c *schemaCache) pick(ctx context.Context, conn *db.Connection) error {
	if c.active != "" {
		return nil
	}
	list, err := conn.Impl.Schemas(ctx)
	if err != nil {
		return err
	}
	c.active = openingSchema(list, conn.Impl)
	return nil
}

// openingSchema is the schema p's connection names; else its default when that has tables,
// else the first that has, so a database kept outside public does not look empty.
func openingSchema(list []db.SchemaName, p db.Provider) string {
	if chosen := p.ChosenSchema(); chosen != "" {
		return chosen
	}
	def := p.DefaultSchema()
	if i := slices.IndexFunc(list, func(s db.SchemaName) bool { return s.Name == def && s.Tables > 0 }); i < 0 {
		if j := slices.IndexFunc(list, func(s db.SchemaName) bool { return s.Tables > 0 }); j >= 0 {
			return list[j].Name
		}
	}
	return def
}

// get returns the cached schema for conn, introspecting it when missing or forced.
func (c *schemaCache) get(ctx context.Context, conn *db.Connection, force bool) (*db.Schema, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.forConn(conn)
	if !force && c.schema != nil {
		return c.schema, nil
	}
	if err := c.pick(ctx, conn); err != nil {
		return nil, err
	}
	sch, err := introspect(ctx, conn, c.active)
	if err != nil {
		return nil, err
	}
	c.schema = sch
	return sch, nil
}

// console is the schema console SQL resolves names in: "" when it is the default one.
func (c *schemaCache) console(ctx context.Context, conn *db.Connection) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.forConn(conn)
	if err := c.pick(ctx, conn); err != nil {
		return "", err
	}
	if c.active == conn.Impl.DefaultSchema() {
		return "", nil
	}
	return c.active, nil
}

// shown is the name of the schema the studio shows, which new tables go in.
func (c *schemaCache) shown(ctx context.Context, conn *db.Connection) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.forConn(conn)
	if err := c.pick(ctx, conn); err != nil {
		return "", err
	}
	return c.active, nil
}

// introspect reads a schema without migration-tool bookkeeping tables (goose,
// Flyway, Prisma...): the studio never shows them; console SQL still reaches them.
func introspect(ctx context.Context, conn *db.Connection, name string) (*db.Schema, error) {
	sch, err := conn.Impl.IntrospectSchema(ctx, name)
	if err != nil {
		return nil, err
	}
	tables := sch.Tables[:0:0]
	for _, t := range sch.Tables {
		if db.IsUserTable(t.Name) {
			tables = append(tables, t)
		}
	}
	relations := sch.Relations[:0:0]
	for _, r := range sch.Relations {
		if db.IsUserTable(r.SourceTable) && db.IsUserTable(r.TargetTable) {
			relations = append(relations, r)
		}
	}
	outside := sch.Outside[:0:0]
	for _, r := range sch.Outside {
		if db.IsUserTable(r.SourceTable) {
			outside = append(outside, r)
		}
	}
	sch.Tables, sch.Relations, sch.Outside = tables, relations, outside
	return sch, nil
}

// invalidate drops the cached schema, e.g. after console SQL that may have run DDL; the
// chosen schema stays.
func (c *schemaCache) invalidate() {
	c.mu.Lock()
	c.schema = nil
	c.mu.Unlock()
}

// Schemas lists the schemas the connection can show and the one shown.
func (s *Service) Schemas(ctx context.Context) (SchemaList, error) {
	conn, err := s.conn()
	if err != nil {
		return SchemaList{}, err
	}
	list, err := conn.Impl.Schemas(ctx)
	if err != nil {
		return SchemaList{}, err
	}
	s.schemas.mu.Lock()
	defer s.schemas.mu.Unlock()
	s.schemas.forConn(conn)
	if err := s.schemas.pick(ctx, conn); err != nil {
		return SchemaList{}, err
	}
	return SchemaList{Schemas: list, Active: s.schemas.active}, nil
}

// SetSchema shows another schema; only one Schemas lists may be chosen.
func (s *Service) SetSchema(ctx context.Context, name string) error {
	conn, err := s.conn()
	if err != nil {
		return err
	}
	list, err := conn.Impl.Schemas(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(list, func(sn db.SchemaName) bool { return sn.Name == name }) {
		return invalid(fmt.Errorf("unknown schema %q", name))
	}
	s.schemas.mu.Lock()
	defer s.schemas.mu.Unlock()
	s.schemas.forConn(conn)
	s.schemas.active, s.schemas.schema = name, nil
	return nil
}

// table resolves a client-supplied table name, re-introspecting once on a miss
// so tables created outside NexusQL are found.
func (s *Service) table(ctx context.Context, conn *db.Connection, name string) (db.Table, error) {
	t, v, err := s.lookup(ctx, conn, name)
	if v != nil {
		return db.Table{}, invalid(fmt.Errorf("%s is a view; views are read-only", v.Name))
	}
	return t, err
}

// readable is the table or view to read rows from; a view reads as a table without keys.
func (s *Service) readable(ctx context.Context, conn *db.Connection, name string) (db.Table, error) {
	t, v, err := s.lookup(ctx, conn, name)
	if v != nil {
		return db.Table{Name: v.Name, Schema: v.Schema, Fields: v.Fields}, nil
	}
	return t, err
}

// lookup finds name among the tables, else the views, reloading the schema once if missing.
func (s *Service) lookup(ctx context.Context, conn *db.Connection, name string) (db.Table, *db.View, error) {
	for _, force := range []bool{false, true} {
		sch, err := s.schemas.get(ctx, conn, force)
		if err != nil {
			return db.Table{}, nil, err
		}
		if t, ok := sch.Table(name); ok {
			return t, nil, nil
		}
		if v, ok := sch.View(name); ok {
			return db.Table{}, &v, nil
		}
	}
	return db.Table{}, nil, invalid(fmt.Errorf("unknown table %q", name))
}

// field resolves a client-supplied column name of t.
func field(t db.Table, name string) (db.Field, error) {
	if f, ok := t.Field(name); ok {
		return f, nil
	}
	return db.Field{}, invalid(fmt.Errorf("unknown column %q in %s", name, t.Name))
}
