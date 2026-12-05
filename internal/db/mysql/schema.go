package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

const queryColumns = `
SELECT
    c.TABLE_NAME,
    c.COLUMN_NAME,
    c.DATA_TYPE,
    c.COLUMN_TYPE,
    c.IS_NULLABLE,
    c.COLUMN_DEFAULT,
    c.COLUMN_KEY,
    c.EXTRA,
    COALESCE(c.GENERATION_EXPRESSION, ''), -- NULL on MariaDB for a plain column
    c.COLUMN_COMMENT,
    -- Against the database default, not the table's: a column taking a table's own collation has it.
    CASE WHEN c.COLLATION_NAME <> s.DEFAULT_COLLATION_NAME THEN c.COLLATION_NAME ELSE '' END
FROM information_schema.columns c
JOIN information_schema.SCHEMATA s ON s.SCHEMA_NAME = c.TABLE_SCHEMA
WHERE c.TABLE_SCHEMA = ?
ORDER BY c.TABLE_NAME, c.ORDINAL_POSITION
`

// queryTableCollations lists tables whose default collation is not the database's.
const queryTableCollations = `
SELECT t.TABLE_NAME, t.TABLE_COLLATION
FROM information_schema.TABLES t
JOIN information_schema.SCHEMATA s ON s.SCHEMA_NAME = t.TABLE_SCHEMA
WHERE t.TABLE_SCHEMA = ? AND t.TABLE_TYPE = 'BASE TABLE' AND t.TABLE_COLLATION <> s.DEFAULT_COLLATION_NAME
`

const queryForeignKeys = `
SELECT
    k.CONSTRAINT_NAME,
    k.TABLE_NAME,
    k.COLUMN_NAME,
    k.REFERENCED_TABLE_NAME,
    k.REFERENCED_COLUMN_NAME,
    k.ORDINAL_POSITION,
    r.DELETE_RULE,
    r.UPDATE_RULE,
    k.REFERENCED_TABLE_SCHEMA = k.TABLE_SCHEMA,
    k.REFERENCED_TABLE_SCHEMA
FROM information_schema.key_column_usage k
JOIN information_schema.REFERENTIAL_CONSTRAINTS r
  ON r.CONSTRAINT_SCHEMA = k.TABLE_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME AND r.TABLE_NAME = k.TABLE_NAME
WHERE k.TABLE_SCHEMA = ?
  AND k.REFERENCED_TABLE_NAME IS NOT NULL
ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
`

func (p *provider) IntrospectSchema(ctx context.Context, schema string) (*db.Schema, error) {
	schema, err := p.resolveSchema(ctx, schema)
	if err != nil {
		return nil, fmt.Errorf("resolve schema: %w", err)
	}

	relations, outside, fkCols, err := p.introspectForeignKeys(ctx, schema)
	if err != nil {
		return nil, fmt.Errorf("introspect foreign keys: %w", err)
	}

	tables, enums, err := p.introspectColumns(ctx, schema, fkCols)
	if err != nil {
		return nil, fmt.Errorf("introspect columns: %w", err)
	}
	tables, views, enums, err := p.splitViews(ctx, schema, tables, enums)
	if err != nil {
		return nil, fmt.Errorf("introspect views: %w", err)
	}
	tables, sequences, err := p.splitSequences(ctx, schema, tables)
	if err != nil {
		return nil, fmt.Errorf("introspect sequences: %w", err)
	}
	if err := p.introspectIndexes(ctx, schema, tables); err != nil {
		return nil, fmt.Errorf("introspect indexes: %w", err)
	}
	if err := p.introspectTriggers(ctx, schema, tables); err != nil {
		return nil, fmt.Errorf("introspect triggers: %w", err)
	}
	if err := p.introspectChecks(ctx, schema, tables); err != nil {
		return nil, fmt.Errorf("introspect checks: %w", err)
	}
	if err := p.introspectTableCollations(ctx, schema, tables); err != nil {
		return nil, fmt.Errorf("introspect table collations: %w", err)
	}

	return &db.Schema{
		Tables:    tables,
		Relations: relations,
		Enums:     enums,
		Views:     views,
		Sequences: sequences,
		Outside:   outside,
	}, nil
}

// resolveSchema returns the database to introspect. Unlike Postgres, MySQL
// has no separate "public"-style default schema — schema and database are
// the same concept — so an empty schema falls back to whatever database
// the connection's DSN selected, via SELECT DATABASE().
func (p *provider) resolveSchema(ctx context.Context, schema string) (string, error) {
	if schema != "" {
		return schema, nil
	}

	var dbName sql.NullString
	if err := p.conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&dbName); err != nil {
		return "", fmt.Errorf("query current database: %w", err)
	}
	if !dbName.Valid || dbName.String == "" {
		return "", fmt.Errorf("no database selected on this connection")
	}
	return dbName.String, nil
}

type fkRow struct {
	constraintName string
	tableName      string
	columnName     string
	refTable       string
	refColumn      string
	ordinalPos     int
	onDelete       string
	onUpdate       string
	local          bool // the referenced table is in this database
	refSchema      string
}

// introspectForeignKeys returns relations into this database and apart those into others, grouped
// per constraint, and every FK column for IsForeignKey.
func (p *provider) introspectForeignKeys(ctx context.Context, schema string) (relations, outside []db.Relation, fkCols map[string]map[string]bool, err error) {
	rows, err := p.conn.QueryContext(ctx, queryForeignKeys, schema)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()

	var all []fkRow
	for rows.Next() {
		var r fkRow
		if err := rows.Scan(
			&r.constraintName,
			&r.tableName,
			&r.columnName,
			&r.refTable,
			&r.refColumn,
			&r.ordinalPos,
			&r.onDelete,
			&r.onUpdate,
			&r.local,
			&r.refSchema,
		); err != nil {
			return nil, nil, nil, fmt.Errorf("scan foreign key: %w", err)
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}

	fkCols = make(map[string]map[string]bool)
	groups := make(map[string][]fkRow)
	var groupOrder []string

	for _, r := range all {
		if fkCols[r.tableName] == nil {
			fkCols[r.tableName] = make(map[string]bool)
		}
		fkCols[r.tableName][r.columnName] = true

		key := r.tableName + "\x00" + r.constraintName
		if _, exists := groups[key]; !exists {
			groupOrder = append(groupOrder, key)
		}
		groups[key] = append(groups[key], r)
	}

	relations = make([]db.Relation, 0, len(groupOrder))
	for _, key := range groupOrder {
		group := groups[key] // rows arrive in ORDINAL_POSITION order
		var src, dst []string
		for _, r := range group {
			src = append(src, r.columnName)
			dst = append(dst, r.refColumn)
		}
		r := db.Relation{
			ConstraintName: group[0].constraintName,
			SourceTable:    group[0].tableName,
			SourceField:    src[0],
			TargetTable:    group[0].refTable,
			TargetField:    dst[0],
			SourceFields:   src,
			TargetFields:   dst,
			OnDelete:       db.RefAction(group[0].onDelete),
			OnUpdate:       db.RefAction(group[0].onUpdate),
		}
		if !group[0].local { // its target is a table we don't load
			r.TargetSchema = group[0].refSchema
			outside = append(outside, r)
			continue
		}
		relations = append(relations, r)
	}

	return relations, outside, fkCols, nil
}

func (p *provider) introspectColumns(ctx context.Context, schema string, fkCols map[string]map[string]bool) ([]db.Table, []db.EnumType, error) {
	rows, err := p.conn.QueryContext(ctx, queryColumns, schema)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	tableMap := make(map[string]*db.Table)
	var tableOrder []string
	var enums []db.EnumType

	for rows.Next() {
		var (
			tableName  string
			columnName string
			dataType   string
			columnType string
			isNullable string
			columnDef  sql.NullString
			columnKey  string
			extra      string
			genExpr    string
			comment    string
			collation  string
		)

		if err := rows.Scan(
			&tableName, &columnName, &dataType, &columnType,
			&isNullable, &columnDef, &columnKey, &extra, &genExpr, &comment, &collation,
		); err != nil {
			return nil, nil, fmt.Errorf("scan column: %w", err)
		}

		if _, exists := tableMap[tableName]; !exists {
			tableMap[tableName] = &db.Table{Name: tableName, Schema: schema, Fields: make([]db.Field, 0)}
			tableOrder = append(tableOrder, tableName)
		}

		fieldType := normalizeType(dataType, columnType)

		// MySQL enums are inline on the column (COLUMN_TYPE =
		// "enum('a','b','c')") rather than a named catalog type, so there's
		// no natural enum name to reuse.
		if strings.ToLower(dataType) == "enum" {
			values, perr := parseEnumValues(columnType)
			if perr != nil {
				return nil, nil, fmt.Errorf("parse enum values for %s.%s: %w", tableName, columnName, perr)
			}
			enumName := enumTypeName(tableName, columnName)
			enums = append(enums, db.EnumType{Name: enumName, Values: values})
			fieldType = db.FieldType(enumName)
		}

		var generated *db.Generated
		if x := strings.ToUpper(extra); strings.Contains(x, "STORED GENERATED") || strings.Contains(x, "VIRTUAL GENERATED") {
			generated = &db.Generated{Expr: unescapeClause(genExpr), Stored: strings.Contains(x, "STORED")}
		}

		var defaultValue *string
		switch {
		case p.maria && columnDef.Valid && columnDef.String != "NULL": // NULL: none, or DEFAULT NULL
			v := mariaDefault(columnDef.String)
			defaultValue = &v
		case !p.maria && columnDef.Valid:
			v := defaultExpr(columnDef.String, dataType, extra)
			defaultValue = &v
		}

		tableMap[tableName].Fields = append(tableMap[tableName].Fields, db.Field{
			Name:          columnName,
			Type:          fieldType,
			Nullable:      isNullable == "YES",
			IsPrimaryKey:  columnKey == "PRI",
			IsForeignKey:  fkCols[tableName][columnName],
			AutoGenerated: strings.Contains(strings.ToLower(extra), "auto_increment"),
			DefaultValue:  defaultValue,
			NativeType:    nativeType(columnType),
			Generated:     generated,
			Comment:       comment,
			OnUpdate:      onUpdate(extra),
			Collation:     collation,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	tables := make([]db.Table, 0, len(tableOrder))
	for _, name := range tableOrder {
		tables = append(tables, *tableMap[name])
	}

	return tables, enums, nil
}

// parseEnumValues extracts the literal values from a MySQL COLUMN_TYPE
// string of the form enum('a','b','c').
func parseEnumValues(columnType string) ([]string, error) {
	open := strings.IndexByte(columnType, '(')
	if open == -1 || !strings.HasSuffix(columnType, ")") {
		return nil, fmt.Errorf("malformed enum column type: %q", columnType)
	}
	inner := []rune(columnType[open+1 : len(columnType)-1])

	var values []string
	var current strings.Builder
	inQuote := false

	for i := 0; i < len(inner); i++ {
		c := inner[i]

		if !inQuote {
			if c == '\'' {
				inQuote = true
			}
			continue // commas/whitespace between values are ignored
		}

		if c == '\'' {
			if i+1 < len(inner) && inner[i+1] == '\'' {
				current.WriteRune('\'')
				i++
				continue
			}
			inQuote = false
			values = append(values, current.String())
			current.Reset()
			continue
		}

		current.WriteRune(c)
	}

	if inQuote {
		return nil, fmt.Errorf("malformed enum column type: unterminated quote in %q", columnType)
	}

	return values, nil
}

// DefaultSchema returns "" so callers fall through to resolveSchema's
// SELECT DATABASE() fallback, rather than a hardcoded literal that would
// never match the user's actual database name.
func (p *provider) DefaultSchema() string {
	return ""
}

// enumTypeName names the synthesized type of an inline MySQL ENUM column.
func enumTypeName(table, column string) string {
	return table + "_" + column
}

// defaultExpr turns COLUMN_DEFAULT, which shows literals unquoted, into the SQL
// expression a CREATE TABLE would carry.
// onUpdate is the expression EXTRA's "on update X" sets the column to; "" when there is none.
func onUpdate(extra string) string {
	i := strings.Index(strings.ToLower(extra), "on update ")
	if i < 0 {
		return ""
	}
	if f := strings.Fields(extra[i+len("on update "):]); len(f) > 0 {
		return currentTimestamp(f[0])
	}
	return ""
}

// currentTimestamp writes MariaDB's current_timestamp() and current_timestamp(3) as MySQL does:
// CURRENT_TIMESTAMP and CURRENT_TIMESTAMP(3). Anything else is returned as it is.
func currentTimestamp(v string) string {
	m := currentTS.FindStringSubmatch(v)
	if m == nil {
		return v
	}
	if m[1] == "" {
		return "CURRENT_TIMESTAMP"
	}
	return "CURRENT_TIMESTAMP(" + m[1] + ")"
}

var currentTS = regexp.MustCompile(`(?i)^current_timestamp(?:\((\d*)\))?$`)

// mariaDefault is a MariaDB COLUMN_DEFAULT, already SQL: a quoted literal, a number, or an
// expression, which goes in parentheses as MySQL shows one.
func mariaDefault(v string) string {
	if strings.HasPrefix(v, "'") || numberLit.MatchString(v) {
		return v
	}
	if ts := currentTimestamp(v); ts != v {
		return ts
	}
	return "(" + v + ")"
}

var numberLit = regexp.MustCompile(`^-?\d+(\.\d+)?([eE][-+]?\d+)?$`)

// nativeType drops an integer's display width, int(11), which MySQL 8.0.19 stopped showing and
// which changes nothing; tinyint(1), a boolean, and ZEROFILL columns keep theirs.
func nativeType(columnType string) string {
	lower := strings.ToLower(columnType)
	if strings.HasPrefix(lower, "tinyint(1)") || strings.Contains(lower, "zerofill") {
		return columnType
	}
	return intWidth.ReplaceAllString(columnType, "$1")
}

var intWidth = regexp.MustCompile(`(?i)^(tinyint|smallint|mediumint|int|bigint)\(\d+\)`)

func defaultExpr(v, dataType, extra string) string {
	switch {
	case strings.Contains(strings.ToUpper(extra), "DEFAULT_GENERATED"):
		if strings.HasPrefix(strings.ToUpper(v), "CURRENT_TIMESTAMP") {
			return v
		}
		return "(" + v + ")" // only CURRENT_TIMESTAMP may go without parentheses
	case numericTypes[strings.ToLower(dataType)]:
		return v
	default:
		return "'" + strings.ReplaceAll(v, "'", "''") + "'"
	}
}

var numericTypes = map[string]bool{
	"tinyint": true, "smallint": true, "mediumint": true, "int": true, "integer": true, "bigint": true,
	"decimal": true, "numeric": true, "float": true, "double": true, "bit": true,
}

// introspectTableCollations sets each table's own default collation, where it has one.
func (p *provider) introspectTableCollations(ctx context.Context, schema string, tables []db.Table) error {
	rows, err := p.conn.QueryContext(ctx, queryTableCollations, schema)
	if err != nil {
		return err
	}
	defer rows.Close()
	byName := make(map[string]string)
	for rows.Next() {
		var name, collation string
		if err := rows.Scan(&name, &collation); err != nil {
			return err
		}
		byName[name] = collation
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range tables {
		tables[i].Collation = byName[tables[i].Name]
	}
	return nil
}

// Schemas is nil: a connection reaches one database.
func (p *provider) Schemas(context.Context) ([]db.SchemaName, error) { return nil, nil }
