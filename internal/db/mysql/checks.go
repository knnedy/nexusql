package mysql

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// CHECK constraint names are unique per schema, so the join by name is exact.
const queryChecks = `
SELECT tc.TABLE_NAME, cc.CONSTRAINT_NAME, cc.CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS cc
JOIN information_schema.TABLE_CONSTRAINTS tc
  ON tc.CONSTRAINT_SCHEMA = cc.CONSTRAINT_SCHEMA AND tc.CONSTRAINT_NAME = cc.CONSTRAINT_NAME
WHERE cc.CONSTRAINT_SCHEMA = ? AND tc.CONSTRAINT_TYPE = 'CHECK'
ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
`

// MariaDB names checks per table (a column's after the column) and lists the table itself.
const queryChecksMaria = `
SELECT TABLE_NAME, CONSTRAINT_NAME, CHECK_CLAUSE
FROM information_schema.CHECK_CONSTRAINTS
WHERE CONSTRAINT_SCHEMA = ?
ORDER BY TABLE_NAME, CONSTRAINT_NAME
`

// introspectChecks reads CHECK constraints and the field facts they give. Servers before
// 8.0.16 have no CHECK_CONSTRAINTS table (they ignore CHECK), so there is nothing to read.
func (p *provider) introspectChecks(ctx context.Context, schema string, tables []db.Table) error {
	query := queryChecks
	if p.maria {
		query = queryChecksMaria
	}
	rows, err := p.conn.QueryContext(ctx, query, schema)
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1109 { // unknown table in information_schema
		return nil
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := map[string]*db.Table{}
	for i := range tables {
		byName[tables[i].Name] = &tables[i]
	}
	for rows.Next() {
		var table, name, clause string
		if err := rows.Scan(&table, &name, &clause); err != nil {
			return err
		}
		t := byName[table]
		if t == nil || p.maria && jsonColumn(t, clause) {
			continue
		}
		t.Checks = append(t.Checks, db.Check{Name: name, Expr: unescapeClause(clause)})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range tables {
		tables[i].ApplyChecks(sqlscan.MySQL, clean)
	}
	return nil
}

// jsonColumn turns a LONGTEXT column with MariaDB's CHECK (json_valid(col)) into the JSON
// column it was declared as, reporting whether the clause was that check.
func jsonColumn(t *db.Table, clause string) bool {
	m := jsonValid.FindStringSubmatch(clause)
	if m == nil {
		return false
	}
	for i := range t.Fields {
		if f := &t.Fields[i]; f.Name == m[1] && strings.EqualFold(f.NativeType, "longtext") {
			f.Type, f.NativeType, f.Collation = db.FieldTypeJSON, "json", "" // JSON implies utf8mb4_bin
			return true
		}
	}
	return false
}

var jsonValid = regexp.MustCompile("^json_valid\\(`([^`]+)`\\)$")

// clean drops the charset introducers MySQL adds to strings, _utf8mb4'x' is 'x', and the type
// MariaDB puts before a date: TIMESTAMP'2031-06-01 12:00:00'.
func clean(toks []db.Token) []db.Token {
	var t []db.Token
	for i, tk := range toks {
		typed := tk.IsWord("TIMESTAMP") || tk.IsWord("DATE") || tk.IsWord("DATETIME") || tk.IsWord("TIME")
		if tk.Kind == 'w' && (strings.HasPrefix(tk.Text, "_") || typed) && i+1 < len(toks) && toks[i+1].Kind == 's' {
			continue
		}
		t = append(t, tk)
	}
	return t
}

// unescapeClause undoes the backslash escaping MySQL 8.4 stores CHECK_CLAUSE
// with; a clause with a bare quote is not escaped and is kept.
func unescapeClause(clause string) string {
	if strings.Contains(clause, `\'`) && !hasBareQuote(clause) {
		return strings.NewReplacer(`\\`, `\`, `\'`, `'`).Replace(clause)
	}
	return clause
}

// hasBareQuote reports a quote not preceded by a backslash: the clause is not escaped.
func hasBareQuote(s string) bool {
	for i := range len(s) {
		if s[i] == '\'' && (i == 0 || s[i-1] != '\\') {
			return true
		}
	}
	return false
}
