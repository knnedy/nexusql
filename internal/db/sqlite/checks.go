package sqlite

import (
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// checks reads every CHECK constraint in a CREATE TABLE as written.
func checks(createSQL string) []db.Check {
	toks := db.Tokenize(createSQL, sqlscan.SQLite)
	var out []db.Check
	for i := 0; i < len(toks); i++ {
		if !toks[i].IsWord("CHECK") || i+1 >= len(toks) || toks[i+1].Kind != '(' {
			continue
		}
		end := db.Closing(toks, i+1)
		c := db.Check{Expr: strings.TrimSpace(createSQL[toks[i+1].End:toks[end].Pos])}
		if i >= 2 && toks[i-2].IsWord("CONSTRAINT") {
			c.Name = toks[i-1].Text
		}
		out = append(out, c)
		i = end
	}
	return out
}

// generatedExprs maps each generated column in a CREATE TABLE, by lower-cased name, to its
// expression: the text in its AS (...).
func generatedExprs(createSQL string) map[string]string {
	toks := db.Tokenize(createSQL, sqlscan.SQLite)
	open := slices.IndexFunc(toks, func(t db.Token) bool { return t.Kind == '(' })
	out := map[string]string{}
	if open < 0 {
		return out
	}
	end := db.Closing(toks, open)
	start := open + 1
	for i, depth := open+1, 0; i <= end; i++ {
		switch toks[i].Kind {
		case '(':
			depth++
			if toks[i-1].IsWord("AS") { // DDL has no other AS (: CAST names a type
				close := db.Closing(toks, i)
				out[strings.ToLower(toks[start].Text)] = strings.TrimSpace(createSQL[toks[i].End:toks[close].Pos])
			}
		case ')':
			depth--
		case ',':
			if depth == 0 {
				start = i + 1
			}
		}
	}
	return out
}
