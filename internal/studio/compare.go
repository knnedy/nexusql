package studio

import (
	"context"
	"fmt"
	"slices"

	"github.com/knnedy/nexusql/internal/db"
)

// Comparison is the open schema against one of another project's.
type Comparison struct {
	There   ComparedProject `json:"there"`
	Schema  string          `json:"schema"`  // the schema read there
	Schemas []db.SchemaName `json:"schemas"` // there's others to pick; nil: one per connection
	Diff    db.SchemaDiff   `json:"diff"`
}

// ComparedProject names the project compared with.
type ComparedProject struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Provider db.ProviderKind `json:"provider"`
}

// CompareWith reads project id's schema (its opening one when schema is "") on a connection of
// its own, which only introspects and closes after, and diffs the open schema against it.
func (s *Service) CompareWith(ctx context.Context, id, schema string) (Comparison, error) {
	here, err := s.Schema(ctx, "")
	if err != nil {
		return Comparison{}, err
	}
	p, err := s.projects.Get(id)
	if err != nil {
		return Comparison{}, classifyProjectErr(err)
	}
	conn, err := s.dial(ctx, p.URI, false)
	if err != nil {
		return Comparison{}, err
	}
	defer conn.Close()

	list, err := conn.Impl.Schemas(ctx)
	if err != nil {
		return Comparison{}, err
	}
	switch {
	case schema == "":
		schema = openingSchema(list, conn.Impl.DefaultSchema())
	case !slices.ContainsFunc(list, func(sn db.SchemaName) bool { return sn.Name == schema }):
		return Comparison{}, invalid(fmt.Errorf("%s has no schema %q", p.Name, schema))
	}
	there, err := introspect(ctx, conn, schema)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{
		There:   ComparedProject{ID: p.ID, Name: p.Name, Provider: conn.Kind},
		Schema:  schema,
		Schemas: list,
		Diff:    db.Compare(here, there),
	}, nil
}
