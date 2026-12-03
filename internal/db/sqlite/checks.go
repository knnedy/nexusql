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

// columnDef is one top-level definition in a CREATE TABLE: a column, or a table constraint.
type columnDef struct {
	name string     // the first token, lower-cased: a column's name, or UNIQUE, CHECK, ...
	toks []db.Token // every token of the definition, the name first
}

// columnDefs splits a CREATE TABLE's parenthesised body at its top-level commas.
func columnDefs(toks []db.Token) []columnDef {
	open := slices.IndexFunc(toks, func(t db.Token) bool { return t.Kind == '(' })
	if open < 0 {
		return nil
	}
	end := db.Closing(toks, open)
	var out []columnDef
	start := open + 1
	for i, depth := open+1, 0; i <= end; i++ {
		switch k := toks[i].Kind; {
		case k == '(':
			depth++
		case k == ')' && i < end:
			depth--
		case k == ',' && depth == 0, i == end:
			if i > start {
				out = append(out, columnDef{name: strings.ToLower(toks[start].Text), toks: toks[start:i]})
			}
			start = i + 1
		}
	}
	return out
}

// generatedExprs maps each generated column in a CREATE TABLE, by lower-cased name, to its
// expression: the text in its AS (...).
func generatedExprs(createSQL string) map[string]string {
	out := map[string]string{}
	for _, d := range columnDefs(db.Tokenize(createSQL, sqlscan.SQLite)) {
		for i := 1; i < len(d.toks); i++ {
			if d.toks[i].Kind == '(' && d.toks[i-1].IsWord("AS") { // DDL has no other AS (: CAST names a type
				close := db.Closing(d.toks, i)
				out[d.name] = strings.TrimSpace(createSQL[d.toks[i].End:d.toks[close].Pos])
				break
			}
		}
	}
	return out
}

// collations maps each column in a CREATE TABLE, by lower-cased name, to its own COLLATE;
// BINARY, the default, and collations inside parentheses (constraints, CHECKs) are left out.
func collations(createSQL string) map[string]string {
	out := map[string]string{}
	for _, d := range columnDefs(db.Tokenize(createSQL, sqlscan.SQLite)) {
		depth := 0
		for i, t := range d.toks {
			switch {
			case t.Kind == '(':
				depth++
			case t.Kind == ')':
				depth--
			case depth == 0 && t.IsWord("COLLATE") && i+1 < len(d.toks) && !strings.EqualFold(d.toks[i+1].Text, "BINARY"):
				out[d.name] = d.toks[i+1].Text
			}
		}
	}
	return out
}
