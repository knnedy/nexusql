package studio

import (
	"context"
	"slices"

	"github.com/knnedy/nexusql/internal/db"
)

// rebuildShapes are the schema just before spec's column changes (its index and column deletes
// done) and just after them, for a dialect that rebuilds the table to change columns.
func (s *Service) rebuildShapes(ctx context.Context, conn *db.Connection, sch *db.Schema, freed db.Table, spec ChangeSpec) (before, after *db.Schema, err error) {
	d := conn.Impl.Editing()
	gone := func(cols []string) bool {
		return slices.ContainsFunc(cols, func(c string) bool { return slices.Contains(spec.Drops, c) })
	}
	pre := freed
	pre.Fields = slices.DeleteFunc(slices.Clone(freed.Fields), func(f db.Field) bool { return slices.Contains(spec.Drops, f.Name) })
	var kept []db.Relation
	for _, r := range sch.Relations {
		if r.SourceTable != pre.Name || !gone(r.SourceFields) {
			kept = append(kept, r)
		}
	}
	before = with(sch, pre, kept)

	post := pre
	post.Fields = slices.Clone(pre.Fields)
	changes := map[string]ColumnChangeSpec{}
	for _, c := range spec.Changes {
		changes[c.Column] = c
	}
	rels := slices.DeleteFunc(slices.Clone(kept), func(r db.Relation) bool {
		c, ok := changes[r.SourceField]
		return r.SourceTable == pre.Name && ok && (c.DropReference || c.Reference != nil)
	})
	for i, f := range post.Fields {
		c, ok := changes[f.Name]
		if !ok {
			continue
		}
		kind := db.KindOf(f)
		if c.Kind != "" {
			kind = db.ColumnKind(c.Kind)
			post.Fields[i].NativeType = d.Types[kind]
		}
		if c.Required != nil {
			post.Fields[i].Nullable = !*c.Required
		}
		if c.Default != nil {
			def, err := newDefault(f.Name, *c.Default)
			if err != nil {
				return nil, nil, err
			}
			if post.Fields[i].DefaultValue, err = db.DefaultSQL(d, db.NewColumn{Name: f.Name, Kind: kind, Default: def}); err != nil {
				return nil, nil, invalid(err)
			}
		}
		if c.Reference != nil {
			ref, err := s.reference(ctx, conn, f.Name, c.Reference)
			if err != nil {
				return nil, nil, err
			}
			rels = append(rels, db.Relation{SourceTable: pre.Name, SourceField: f.Name, SourceFields: []string{f.Name},
				TargetTable: ref.Table.Name, TargetField: ref.Field.Name, TargetFields: []string{ref.Field.Name}, OnDelete: ref.OnDelete})
		}
	}
	return before, with(sch, post, rels), nil
}

// with is sch with table t in place of the one of its name, and these relations.
func with(sch *db.Schema, t db.Table, rels []db.Relation) *db.Schema {
	out := *sch
	out.Tables = slices.Clone(sch.Tables)
	out.Tables[slices.IndexFunc(out.Tables, func(o db.Table) bool { return o.Name == t.Name })] = t
	out.Relations = rels
	return &out
}
