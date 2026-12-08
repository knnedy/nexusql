package sqlite

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// indexes lists the table's plain unique column sets (constraints and full unique indexes),
// by name, then its other indexes by name, with their sort order, expressions and WHERE.
func (p *provider) indexes(ctx context.Context, table string) ([]db.UniqueKey, []db.Index, error) {
	rows, err := p.conn.QueryContext(ctx, fmt.Sprintf("PRAGMA index_list(%s)", quoteIdent(table)))
	if err != nil {
		return nil, nil, err
	}
	type entry struct {
		name                      string
		unique, partial, declared bool
	}
	var list []entry
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			rows.Close()
			return nil, nil, err
		}
		if origin != "pk" {
			list = append(list, entry{name, unique == 1, partial == 1, origin == "u"})
		}
	}
	rows.Close() // the one connection is needed for the queries below
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	var keys []db.UniqueKey
	var idx []db.Index
	for _, e := range slices.Backward(list) { // index_list lists newest first
		ix, err := p.index(ctx, e.name)
		if err != nil {
			return nil, nil, err
		}
		if e.unique && !e.partial && len(ix.Columns) == len(ix.Parts) {
			keys = append(keys, db.UniqueKey{Name: e.name, Columns: ix.Columns, Constraint: e.declared})
			continue
		}
		ix.Unique = e.unique
		idx = append(idx, ix)
	}
	slices.SortFunc(idx, func(a, b db.Index) int { return cmp.Compare(a.Name, b.Name) })
	return keys, idx, nil
}

// index reads one index's key parts; expressions and WHERE come from its CREATE INDEX.
func (p *provider) index(ctx context.Context, name string) (db.Index, error) {
	var create sql.NullString // NULL for the indexes behind UNIQUE constraints
	if err := p.conn.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?", name).Scan(&create); err != nil {
		return db.Index{}, err
	}
	texts, where := indexText(create.String)

	rows, err := p.conn.QueryContext(ctx, fmt.Sprintf("PRAGMA index_xinfo(%s)", quoteIdent(name)))
	if err != nil {
		return db.Index{}, err
	}
	defer rows.Close()
	ix := db.Index{Name: name, Columns: []string{}, Where: where}
	for rows.Next() {
		var seqno, cid, desc, key int
		var col, coll sql.NullString
		if err := rows.Scan(&seqno, &cid, &col, &desc, &coll, &key); err != nil {
			return db.Index{}, err
		}
		if key == 0 {
			continue // the rowid SQLite adds to every index
		}
		part := db.IndexPart{Desc: desc == 1}
		if cid >= 0 && col.Valid {
			part.Column = col.String
			ix.Columns = append(ix.Columns, col.String)
		} else if seqno < len(texts) {
			part.Expr = texts[seqno]
		}
		ix.Parts = append(ix.Parts, part)
	}
	return ix, rows.Err()
}

// indexText splits CREATE INDEX … ON t (part, …) [WHERE pred] into each part's text, without
// its ASC, DESC or COLLATE, and the predicate.
func indexText(create string) (parts []string, where string) {
	toks := db.Tokenize(create, sqlscan.SQLite)
	open, on := -1, false
	for i, t := range toks {
		if t.IsWord("ON") {
			on = true
		} else if on && t.Kind == '(' {
			open = i
			break
		}
	}
	if open < 0 {
		return nil, ""
	}
	end := db.Closing(toks, open)
	start, depth := open+1, 0
	for i := open + 1; i <= end; i++ {
		switch k := toks[i].Kind; {
		case k == '(':
			depth++
		case k == ')' && i != end:
			depth--
		case k == ',' && depth == 0 || i == end:
			parts = append(parts, partText(create, toks[start:i]))
			start = i + 1
		}
	}
	if end+2 < len(toks) && toks[end+1].IsWord("WHERE") {
		where = strings.TrimRight(strings.TrimSpace(create[toks[end+2].Pos:]), ";")
	}
	return parts, where
}

// partText is a key part's source text, its sort order, collation and outer parens dropped.
func partText(src string, t []db.Token) string {
	for len(t) > 0 && (t[len(t)-1].IsWord("ASC") || t[len(t)-1].IsWord("DESC")) {
		t = t[:len(t)-1]
	}
	if n := len(t); n >= 2 && t[n-2].IsWord("COLLATE") {
		t = t[:n-2]
	}
	for len(t) >= 2 && t[0].Kind == '(' && db.Closing(t, 0) == len(t)-1 {
		t = t[1 : len(t)-1]
	}
	if len(t) == 0 {
		return ""
	}
	return src[t[0].Pos:t[len(t)-1].End]
}
