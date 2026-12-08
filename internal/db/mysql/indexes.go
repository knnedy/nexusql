package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"

	"github.com/knnedy/nexusql/internal/db"
)

const queryIndexes = `
SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME, %s, COALESCE(COLLATION, 'A')
FROM information_schema.STATISTICS
WHERE TABLE_SCHEMA = ?
ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
`

// introspectIndexes fills each table's primary key, plain unique column sets and other indexes,
// in index name order. MySQL has no partial indexes, so Where stays empty.
func (p *provider) introspectIndexes(ctx context.Context, schema string, tables []db.Table) error {
	rows, err := p.conn.QueryContext(ctx, fmt.Sprintf(queryIndexes, "EXPRESSION"), schema)
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1054 { // no EXPRESSION: MariaDB, MySQL before 8.0.13
		rows, err = p.conn.QueryContext(ctx, fmt.Sprintf(queryIndexes, "NULL"), schema)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	type key struct{ table, index string }
	var order []key
	found := map[key]*db.Index{}
	for rows.Next() {
		var k key
		var nonUnique int
		var col, expr sql.NullString
		var coll string
		if err := rows.Scan(&k.table, &k.index, &nonUnique, &col, &expr, &coll); err != nil {
			return err
		}
		ix := found[k]
		if ix == nil {
			ix = &db.Index{Name: k.index, Columns: []string{}, Unique: nonUnique == 0}
			found[k] = ix
			order = append(order, k)
		}
		part := db.IndexPart{Desc: coll == "D"}
		if col.Valid {
			part.Column = col.String
			ix.Columns = append(ix.Columns, col.String)
		} else {
			part.Expr = expr.String
		}
		ix.Parts = append(ix.Parts, part)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	byName := map[string]*db.Table{}
	for i := range tables {
		byName[tables[i].Name] = &tables[i]
	}
	for _, k := range order {
		t, ix := byName[k.table], found[k]
		switch {
		case t == nil:
		case k.index == "PRIMARY":
			t.PrimaryKey = ix.Columns
		case ix.Unique && len(ix.Columns) == len(ix.Parts):
			t.Unique = append(t.Unique, ix.Columns)
			t.UniqueKeys = append(t.UniqueKeys, db.UniqueKey{Name: k.index, Columns: ix.Columns})
		default:
			t.Indexes = append(t.Indexes, *ix)
		}
	}
	return nil
}
