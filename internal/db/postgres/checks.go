package postgres

import (
	"context"
	"slices"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// CHECK constraints with their expression, as Postgres prints it.
const queryChecks = `
SELECT t.relname, con.conname, pg_get_expr(con.conbin, con.conrelid)
FROM pg_constraint con
JOIN pg_class t ON t.oid = con.conrelid
JOIN pg_namespace n ON n.oid = t.relnamespace
WHERE con.contype = 'c' AND n.nspname = $1
ORDER BY t.relname, con.conname
`

func (p *provider) introspectChecks(ctx context.Context, schema string, tables []db.Table) error {
	rows, err := p.pool.Query(ctx, queryChecks, schema)
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := map[string]*db.Table{}
	for i := range tables {
		byName[tables[i].Name] = &tables[i]
	}
	for rows.Next() {
		var table, name, expr string
		if err := rows.Scan(&table, &name, &expr); err != nil {
			return err
		}
		t := byName[table]
		if t == nil {
			continue
		}
		t.Checks = append(t.Checks, db.Check{Name: name, Expr: expr})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range tables {
		tables[i].ApplyChecks(sqlscan.Postgres, clean)
	}
	return nil
}

// clean strips Postgres's printing from a CHECK body: casts, and IN printed as = ANY (ARRAY[...]).
func clean(t []db.Token) []db.Token {
	t = unwrap(stripCasts(t))
	for k := 0; k+3 < len(t); k++ {
		if t[k].Kind == '=' && t[k+1].IsWord("ANY") && t[k+2].IsWord("ARRAY") && t[k+3].Kind == '[' {
			end := slices.IndexFunc(t[k+4:], func(x db.Token) bool { return x.Kind == ']' })
			if end < 0 {
				return t
			}
			end += k + 4
			return slices.Concat(t[:k], []db.Token{{Kind: 'w', Text: "IN"}, {Kind: '('}}, t[k+4:end], []db.Token{{Kind: ')'}}, t[end+1:])
		}
	}
	return t
}

// stripCasts drops ::type suffixes, including multi-word, sized and array types.
func stripCasts(t []db.Token) []db.Token {
	var out []db.Token
	for i := 0; i < len(t); i++ {
		if t[i].Kind != ':' || i+1 >= len(t) || t[i+1].Kind != ':' {
			out = append(out, t[i])
			continue
		}
		i += 2
		for i < len(t) && t[i].Kind == 'w' && !t[i].IsWord("AND") && !t[i].IsWord("OR") && !t[i].IsWord("IS") {
			i++
		}
		if i < len(t) && t[i].Kind == '(' {
			i = db.Closing(t, i) + 1
		}
		for i+1 < len(t) && t[i].Kind == '[' && t[i+1].Kind == ']' {
			i += 2
		}
		i--
	}
	return out
}

// unwrap removes parentheses around a single token or an ARRAY[...] literal.
func unwrap(t []db.Token) []db.Token {
	for changed := true; changed; {
		changed = false
		for i := range t {
			if t[i].Kind != '(' || i > 0 && t[i-1].Kind == 'w' && !isKeyword(t[i-1]) {
				continue // a call's own parentheses stay: length(x)
			}
			j := db.Closing(t, i)
			inner := t[i+1 : j]
			if len(inner) == 1 || len(inner) > 2 && inner[0].IsWord("ARRAY") && inner[1].Kind == '[' && inner[len(inner)-1].Kind == ']' {
				t, changed = slices.Concat(t[:i], inner, t[j+1:]), true
				break
			}
		}
	}
	return t
}

// isKeyword reports a word that can come before a parenthesis without calling it.
func isKeyword(t db.Token) bool {
	for _, w := range []string{"AND", "OR", "NOT", "IN", "ANY", "BETWEEN", "IS"} {
		if t.IsWord(w) {
			return true
		}
	}
	return false
}
