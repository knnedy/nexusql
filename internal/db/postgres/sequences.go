package postgres

import (
	"context"

	"github.com/knnedy/nexusql/internal/db"
)

// standalone holds for a sequence no column owns: serial and identity columns own theirs
// (pg_depend 'a' and 'i'), and so does one given OWNED BY.
const standalone = `NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_class'::regclass
    AND d.objid = c.oid AND d.deptype IN ('a', 'i'))`

const querySequences = `
SELECT c.relname, format_type(s.seqtypid, NULL), s.seqstart, s.seqincrement, s.seqmin, s.seqmax,
       s.seqcache, s.seqcycle
FROM pg_sequence s
JOIN pg_class c ON c.oid = s.seqrelid
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = $1 AND ` + standalone + `
ORDER BY c.relname
`

// queryDraws pairs each column whose default calls nextval on a standalone sequence of this
// schema with that sequence.
const queryDraws = `
SELECT t.relname, a.attname, c.relname
FROM pg_attrdef ad
JOIN pg_depend dep ON dep.classid = 'pg_attrdef'::regclass AND dep.objid = ad.oid
    AND dep.refclassid = 'pg_class'::regclass
JOIN pg_class c ON c.oid = dep.refobjid AND c.relkind = 'S'
JOIN pg_class t ON t.oid = ad.adrelid
JOIN pg_namespace n ON n.oid = t.relnamespace AND n.oid = c.relnamespace
JOIN pg_attribute a ON a.attrelid = ad.adrelid AND a.attnum = ad.adnum
WHERE n.nspname = $1 AND ` + standalone + `
`

// introspectSequences returns the schema's standalone sequences and marks the columns drawing
// from them, so exports keep their default instead of making each column its own.
func (p *provider) introspectSequences(ctx context.Context, schema string, tables []db.Table) ([]db.Sequence, error) {
	rows, err := p.pool.Query(ctx, querySequences, schema)
	if err != nil {
		return nil, err
	}
	var seqs []db.Sequence
	for rows.Next() {
		var s db.Sequence
		if err := rows.Scan(&s.Name, &s.Type, &s.Start, &s.Increment, &s.Min, &s.Max, &s.Cache, &s.Cycle); err != nil {
			rows.Close()
			return nil, err
		}
		seqs = append(seqs, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = p.pool.Query(ctx, queryDraws, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	draws := make(map[[2]string]string)
	for rows.Next() {
		var table, column, seq string
		if err := rows.Scan(&table, &column, &seq); err != nil {
			return nil, err
		}
		draws[[2]string{table, column}] = seq
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range tables {
		for j := range tables[i].Fields {
			tables[i].Fields[j].Sequence = draws[[2]string{tables[i].Name, tables[i].Fields[j].Name}]
		}
	}
	return seqs, nil
}
