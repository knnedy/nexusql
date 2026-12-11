package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ColumnKind is a column type every dialect can make, by its portable name.
type ColumnKind string

const (
	KindText       ColumnKind = "text"
	KindShortText  ColumnKind = "short_text"
	KindInteger    ColumnKind = "integer"
	KindBigInteger ColumnKind = "big_integer"
	KindAutoNumber ColumnKind = "auto_number" // numbered by the database; only as the primary key
	KindDecimal    ColumnKind = "decimal"
	KindBoolean    ColumnKind = "boolean"
	KindDate       ColumnKind = "date"
	KindDateTime   ColumnKind = "datetime"
	KindJSON       ColumnKind = "json"
	KindUUID       ColumnKind = "uuid"
)

// ColumnKinds lists every kind in the order a menu shows them.
var ColumnKinds = []ColumnKind{
	KindText, KindShortText, KindInteger, KindBigInteger, KindAutoNumber, KindDecimal,
	KindBoolean, KindDate, KindDateTime, KindJSON, KindUUID,
}

// EditDialect is what one dialect needs to write CREATE TABLE and ADD COLUMN.
type EditDialect struct {
	// Types is each kind's DDL type; AutoNumber's includes how it numbers.
	Types       map[ColumnKind]string `json:"types"`
	True, False string                `json:"-"`
	// BackslashEscapes: a backslash in a string literal escapes the next character.
	BackslashEscapes bool `json:"-"`
	// ParenDefaults are kinds whose literal defaults must be written as (expression).
	ParenDefaults map[ColumnKind]bool `json:"-"`
	Add           AddRules            `json:"add"`
	Drop          DropRules           `json:"drop"`
	Change        ChangeRules         `json:"change"`
	// TransactionalDDL: schema changes between BEGIN and COMMIT undo together on failure.
	TransactionalDDL bool `json:"transactional"`
	// Rebuild is how a change that can't be made in place goes through a new copy of the
	// table; nil where none is needed.
	Rebuild *RebuildRules `json:"rebuild,omitempty"`
	Dump    DumpRules     `json:"-"`
	Plans   PlanRules     `json:"-"`
}

// PlanRules are what Explain can do here.
type PlanRules struct {
	Measure bool // run the statement for real rows and times
	// Statistics refreshes what the planner knows of a table, %s the quoted table.
	Statistics string
}

// DumpRules are what a file of rows needs to load on this dialect.
type DumpRules struct {
	// Begin and End open and close the file: a transaction, foreign key checks off and on.
	Begin, End []string
	// Overriding follows the column list when a value is written into an identity that
	// refuses explicit values (IdentityAlways); "" where there is none.
	Overriding string
	// CatchUp moves numbering past the values written: %[1]s and %[2]s are table and column as
	// string literals, %[3]s and %[4]s quoted; "" where the database moves on by itself.
	CatchUp string
	// KeysOn: foreign keys stay checked while rows load, so a key on a cycle or pointing into
	// its own table is written NULL and set once every row is in.
	KeysOn bool
	Bytes  string // a binary literal, %s the hex digits
	// Instant is the layout a time-zone-aware value is written in, in UTC; "" keeps RFC 3339.
	Instant string
}

// StringLiteral quotes s as a string literal of d.
func StringLiteral(d EditDialect, s string) string {
	if d.BackslashEscapes {
		s = strings.ReplaceAll(s, `\`, `\\`)
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// RebuildRules are a rebuild's dialect parts: foreign keys go off around the transaction (a
// dropped table would otherwise delete or null the rows pointing to it), and a check refuses rows
// left pointing nowhere.
type RebuildRules struct {
	KeysOff, KeysOn string `json:"-"`
	// KeyCheck fails the transaction when rows of the table (%s, a string literal) point to no row.
	KeyCheck []string `json:"-"`
}

// DropRules are what ALTER TABLE ... DROP COLUMN refuses beyond keys and columns pointed to.
type DropRules struct {
	Unique       bool `json:"unique"`       // a column in a unique constraint
	Indexed      bool `json:"indexed"`      // a column in an index
	OwnReference bool `json:"ownReference"` // a column that references a table
	Checked      bool `json:"checked"`      // a column a CHECK constraint names
}

// ChangeRules are how this dialect changes a column that exists.
type ChangeRules struct {
	Columns bool `json:"columns"` // type, required, default and reference can change in place
	// WholeColumn: a change restates the whole column (MODIFY COLUMN), not one attribute.
	WholeColumn bool `json:"-"`
	TypeUsing   bool `json:"-"` // a type change converts the values with USING col::type
	// DropForeignKey is the word ALTER TABLE ... DROP takes before a foreign key's name.
	DropForeignKey string `json:"-"`
	DropIndexOn    bool   `json:"-"` // DROP INDEX name ON table, the index name bare
	// DropUniqueConstraint is the word ALTER TABLE ... DROP takes before a UNIQUE declared on
	// the table; "": such a UNIQUE stays until the table is rebuilt.
	DropUniqueConstraint string `json:"-"`
	// DropPrimaryKey: ALTER TABLE ... DROP PRIMARY KEY; else it's dropped by constraint name.
	DropPrimaryKey bool `json:"-"`
	// SwapPrimaryKey: drop and add the primary key in one ALTER TABLE (an auto number stays keyed).
	SwapPrimaryKey bool `json:"-"`
	// DropCheck is the word ALTER TABLE ... DROP takes before a check's name; "": checks stay.
	DropCheck string `json:"-"`
}

// AddRules are what ALTER TABLE ... ADD COLUMN allows beyond a plain column.
type AddRules struct {
	Unique bool `json:"unique"` // the column may be UNIQUE
	// SeparateForeignKey: a reference is its own ADD FOREIGN KEY action, not REFERENCES on the column.
	SeparateForeignKey   bool `json:"-"`
	ReferenceDefault     bool `json:"referenceDefault"`     // a referencing column may have a default
	TimeDefault          bool `json:"timeDefault"`          // the default may be the current time
	RequiredNeedsDefault bool `json:"requiredNeedsDefault"` // NOT NULL needs a default, rows or not
}

// ColumnKey is a column's part in the table's keys.
type ColumnKey string

const (
	KeyNone    ColumnKey = ""
	KeyPrimary ColumnKey = "primary"
	KeyUnique  ColumnKey = "unique"
)

// NewDefault is a column's default: none, the current time, or a plain value.
type NewDefault struct {
	Now   bool
	Value *string
}

// Reference points a new column at an introspected table's key column.
type Reference struct {
	Table    Table
	Field    Field
	OnDelete RefAction // "" means NO ACTION
}

// NewColumn describes a column to create; names are checked by the caller, the rest here.
type NewColumn struct {
	Name       string
	Kind       ColumnKind // ignored with References: the column takes the key's type
	Required   bool
	Default    NewDefault
	Key        ColumnKey
	References *Reference
}

// Quoter quotes names for one dialect; every Provider is one.
type Quoter interface {
	QuoteIdentifier(name string) string
	QuoteTable(t Table) string
}

// CreateTableSQL writes CREATE TABLE for t with cols, keys and references at the end.
func CreateTableSQL(q Quoter, d EditDialect, t Table, cols []NewColumn) (string, error) {
	if len(cols) == 0 {
		return "", errors.New("a table needs at least one column")
	}
	var keys []string
	for _, c := range cols {
		if c.Key == KeyPrimary {
			keys = append(keys, q.QuoteIdentifier(c.Name))
		}
	}
	lines := make([]string, 0, len(cols)+2)
	for _, c := range cols {
		auto := c.Kind == KindAutoNumber && c.References == nil
		if auto && c.Key != KeyPrimary {
			return "", fmt.Errorf("%s: an auto number must be the primary key", c.Name)
		}
		if auto && len(keys) > 1 {
			return "", fmt.Errorf("%s: an auto number must be the only primary key column", c.Name)
		}
		def, err := column(q, d, c)
		if err != nil {
			return "", err
		}
		switch {
		case c.Key == KeyPrimary && len(keys) == 1:
			def += " PRIMARY KEY"
		case c.Key == KeyUnique:
			def += " UNIQUE"
		}
		lines = append(lines, def)
	}
	if len(keys) > 1 {
		lines = append(lines, "PRIMARY KEY ("+strings.Join(keys, ", ")+")")
	}
	for _, c := range cols {
		if c.References != nil {
			lines = append(lines, "FOREIGN KEY ("+q.QuoteIdentifier(c.Name)+") "+references(q, c.References))
		}
	}
	return "CREATE TABLE " + q.QuoteTable(t) + " (\n  " + strings.Join(lines, ",\n  ") + "\n);", nil
}

// AddColumnSQL writes ALTER TABLE t ADD COLUMN c, within what the dialect allows.
func AddColumnSQL(q Quoter, d EditDialect, t Table, c NewColumn) (string, error) {
	r := d.Add
	switch {
	case c.Key == KeyPrimary || (c.Kind == KindAutoNumber && c.References == nil):
		return "", fmt.Errorf("%s: a primary key cannot be added to a table that exists", c.Name)
	case c.Key == KeyUnique && !r.Unique:
		return "", fmt.Errorf("%s: this database cannot add a unique column to a table that exists", c.Name)
	case c.Required && r.RequiredNeedsDefault && c.Default.Value == nil && !c.Default.Now:
		return "", fmt.Errorf("%s: a required column needs a default here", c.Name)
	case c.Default.Now && !r.TimeDefault:
		return "", fmt.Errorf("%s: this database cannot add a column whose default is the current time", c.Name)
	case c.References != nil && c.Default.Value != nil && !r.ReferenceDefault:
		return "", fmt.Errorf("%s: this database cannot add a referencing column with a default", c.Name)
	}
	def, err := column(q, d, c)
	if err != nil {
		return "", err
	}
	if c.Key == KeyUnique {
		def += " UNIQUE"
	}
	out := "ALTER TABLE " + q.QuoteTable(t) + " ADD COLUMN " + def
	if c.References != nil {
		if r.SeparateForeignKey {
			out += ", ADD FOREIGN KEY (" + q.QuoteIdentifier(c.Name) + ") " + references(q, c.References)
		} else {
			out += " " + references(q, c.References)
		}
	}
	return out + ";", nil
}

// column writes c's name, type, NOT NULL and default.
func column(q Quoter, d EditDialect, c NewColumn) (string, error) {
	var typ string
	if c.References != nil {
		switch c.References.OnDelete {
		case "", NoAction, Restrict, Cascade:
		case SetNull:
			if c.Required {
				return "", fmt.Errorf("%s: a required column cannot be set to null when its row is deleted", c.Name)
			}
		default:
			return "", fmt.Errorf("%s: unknown on delete rule %q", c.Name, c.References.OnDelete)
		}
		typ = c.References.Field.NativeType
	} else {
		var ok bool
		if typ, ok = d.Types[c.Kind]; !ok {
			return "", fmt.Errorf("%s: unknown type %q", c.Name, c.Kind)
		}
	}
	switch c.Key {
	case KeyNone, KeyPrimary, KeyUnique:
	default:
		return "", fmt.Errorf("%s: unknown key %q", c.Name, c.Key)
	}
	auto := c.Kind == KindAutoNumber && c.References == nil
	out := q.QuoteIdentifier(c.Name) + " " + typ
	if !auto && (c.Required || c.Key == KeyPrimary) {
		out += " NOT NULL"
	}
	if auto && (c.Default.Now || c.Default.Value != nil) {
		return "", fmt.Errorf("%s: an auto number is numbered by the database and takes no default", c.Name)
	}
	def, err := DefaultSQL(d, c)
	if err != nil {
		return "", err
	}
	if def != nil {
		out += " DEFAULT " + *def
	}
	return out, nil
}

// DefaultSQL is c's default as DDL writes it; nil when it has none.
func DefaultSQL(d EditDialect, c NewColumn) (*string, error) {
	switch {
	case c.Default.Now:
		if c.References != nil || c.Kind != KindDateTime {
			return nil, fmt.Errorf("%s: only a date and time column can default to the current time", c.Name)
		}
		now := "CURRENT_TIMESTAMP"
		return &now, nil
	case c.Default.Value != nil:
		lit, err := defaultLiteral(d, c, *c.Default.Value)
		if err != nil {
			return nil, err
		}
		return &lit, nil
	}
	return nil, nil
}

var (
	wholeNumber = regexp.MustCompile(`^-?[0-9]+$`)
	decimal     = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)
)

// defaultLiteral writes a default value for c's kind: numbers and booleans bare, the rest quoted.
func defaultLiteral(d EditDialect, c NewColumn, v string) (string, error) {
	kind := c.Kind
	if c.References != nil {
		if wholeNumber.MatchString(v) { // keys are mostly numbers; others go quoted
			return v, nil
		}
		kind = KindText
	}
	switch kind {
	case KindInteger, KindBigInteger:
		if !wholeNumber.MatchString(v) {
			return "", fmt.Errorf("%s: the default must be a whole number", c.Name)
		}
		return v, nil
	case KindDecimal:
		if !decimal.MatchString(v) {
			return "", fmt.Errorf("%s: the default must be a number such as 12.50", c.Name)
		}
		return v, nil
	case KindBoolean:
		switch strings.ToLower(v) {
		case "true":
			return d.True, nil
		case "false":
			return d.False, nil
		}
		return "", fmt.Errorf("%s: the default must be true or false", c.Name)
	case KindJSON:
		if !json.Valid([]byte(v)) {
			return "", fmt.Errorf("%s: the default is not valid JSON", c.Name)
		}
	}
	s := StringLiteral(d, v)
	if d.ParenDefaults[kind] {
		s = "(" + s + ")"
	}
	return s, nil
}

// references writes REFERENCES and its delete rule; NO ACTION, the default, goes unsaid.
func references(q Quoter, r *Reference) string {
	out := "REFERENCES " + q.QuoteTable(r.Table) + " (" + q.QuoteIdentifier(r.Field.Name) + ")"
	if r.OnDelete != "" && r.OnDelete != NoAction {
		out += " ON DELETE " + string(r.OnDelete)
	}
	return out
}

// RenameColumnSQL writes ALTER TABLE t RENAME COLUMN from TO to; the values stay.
func RenameColumnSQL(q Quoter, t Table, from, to string) string {
	return "ALTER TABLE " + q.QuoteTable(t) + " RENAME COLUMN " + q.QuoteIdentifier(from) + " TO " + q.QuoteIdentifier(to) + ";"
}

// DropColumnSQL writes ALTER TABLE t DROP COLUMN col.
func DropColumnSQL(q Quoter, t Table, col string) string {
	return "ALTER TABLE " + q.QuoteTable(t) + " DROP COLUMN " + q.QuoteIdentifier(col) + ";"
}

// DropTableSQL writes DROP TABLE t; never CASCADE.
func DropTableSQL(q Quoter, t Table) string {
	return "DROP TABLE " + q.QuoteTable(t) + ";"
}

// DropBlocked says why col can't be dropped from t, or "" when it can; rels are the schema's keys.
func DropBlocked(d EditDialect, t Table, col string, rels []Relation) string {
	if slices.Contains(t.PrimaryKey, col) {
		if len(t.PrimaryKey) == 1 {
			return col + " is the primary key."
		}
		return col + " is part of the primary key."
	}
	for _, r := range rels {
		if r.TargetSchema == "" && r.TargetTable == t.Name && slices.Contains(r.TargetFields, col) {
			return r.SourceTable + "." + strings.Join(r.SourceFields, ", ") + " points to it."
		}
	}
	r := d.Drop
	switch {
	case r.OwnReference && slices.ContainsFunc(rels, func(x Relation) bool { return x.SourceTable == t.Name && slices.Contains(x.SourceFields, col) }):
		return "This database can't delete a column that references another table."
	case r.Unique && slices.ContainsFunc(t.Unique, func(u []string) bool { return slices.Contains(u, col) }):
		return "This database can't delete a unique column."
	case r.Indexed && slices.ContainsFunc(t.Indexes, func(ix Index) bool { return slices.Contains(ix.Columns, col) }):
		return "This database can't delete an indexed column."
	case r.Checked && slices.ContainsFunc(t.Checks, func(c Check) bool { return names(c.Expr, col) }):
		return "This database can't delete a column a CHECK constraint uses."
	}
	return ""
}

// names reports whether expr mentions col as a whole name, quoted or not.
func names(expr, col string) bool {
	re := regexp.MustCompile(`(?i)(^|[^\w$])["` + "`" + `\[]?` + regexp.QuoteMeta(col) + `["` + "`" + `\]]?($|[^\w$])`)
	return re.MatchString(expr)
}

// ColumnChange changes a column that exists, under its current name; nil keeps what it has.
type ColumnChange struct {
	Field    Field
	Kind     *ColumnKind
	Required *bool
	Default  *NewDefault // neither Now nor Value: no default
}

// ChangeColumnSQL writes the statements for ch; whole restates a changed field when the
// dialect changes whole columns. No statements when nothing differs.
func ChangeColumnSQL(q Quoter, d EditDialect, t Table, ch ColumnChange, whole func(Field) string) ([]string, error) {
	f := ch.Field
	kind := KindOf(f)
	switch {
	case !d.Change.Columns:
		return nil, fmt.Errorf("%s: this database can't change a column in place", f.Name)
	case f.Generated != nil:
		return nil, fmt.Errorf("%s: the database computes this column", f.Name)
	case f.IsPrimaryKey:
		return nil, fmt.Errorf("%s: the primary key's columns can't change here", f.Name)
	case f.AutoGenerated && (ch.Kind != nil || ch.Default != nil):
		return nil, fmt.Errorf("%s: this column is numbered by the database", f.Name)
	}
	if ch.Kind != nil {
		if *ch.Kind == KindAutoNumber {
			return nil, fmt.Errorf("%s: a column that exists can't become an auto number", f.Name)
		}
		if _, ok := d.Types[*ch.Kind]; !ok {
			return nil, fmt.Errorf("%s: unknown type %q", f.Name, *ch.Kind)
		}
		kind = *ch.Kind
	}
	var def *string
	if ch.Default != nil {
		c := NewColumn{Name: f.Name, Kind: kind, Default: *ch.Default}
		switch {
		case c.Default.Now && kind != KindDateTime:
			return nil, fmt.Errorf("%s: only a date and time column can default to the current time", f.Name)
		case c.Default.Now:
			now := "CURRENT_TIMESTAMP"
			def = &now
		case c.Default.Value != nil:
			lit, err := defaultLiteral(d, c, *c.Default.Value)
			if err != nil {
				return nil, err
			}
			def = &lit
		}
	}
	required := ch.Required != nil && *ch.Required == f.Nullable // differs from what it is
	if ch.Kind == nil && ch.Default == nil && !required {
		return nil, nil
	}
	alter := "ALTER TABLE " + q.QuoteTable(t)
	col := q.QuoteIdentifier(f.Name)
	if d.Change.WholeColumn {
		next := f
		if ch.Kind != nil {
			next.NativeType = d.Types[kind]
		}
		if required {
			next.Nullable = !*ch.Required
		}
		if ch.Default != nil {
			next.DefaultValue = def
		}
		return []string{alter + " MODIFY COLUMN " + whole(next) + ";"}, nil
	}
	var out []string
	if ch.Kind != nil {
		typ := d.Types[kind]
		stmt := alter + " ALTER COLUMN " + col + " TYPE " + typ
		if d.Change.TypeUsing {
			stmt += " USING " + col + "::" + typ
		}
		out = append(out, stmt+";")
	}
	if required {
		verb := "DROP"
		if *ch.Required {
			verb = "SET"
		}
		out = append(out, alter+" ALTER COLUMN "+col+" "+verb+" NOT NULL;")
	}
	if ch.Default != nil {
		if def == nil {
			out = append(out, alter+" ALTER COLUMN "+col+" DROP DEFAULT;")
		} else {
			out = append(out, alter+" ALTER COLUMN "+col+" SET DEFAULT "+*def+";")
		}
	}
	return out, nil
}

// MatchColumnSQL changes column from of t to be as to is in what differs (Differs): typ is to's
// type as CREATE TABLE writes it, whole restates to where the dialect changes whole columns.
func MatchColumnSQL(q Quoter, d EditDialect, t Table, from, to Field, typ string, whole func(Field) string, differs []string) []string {
	alter := "ALTER TABLE " + q.QuoteTable(t)
	if d.Change.WholeColumn {
		return []string{alter + " MODIFY COLUMN " + whole(to) + ";"}
	}
	alter += " ALTER COLUMN " + q.QuoteIdentifier(from.Name)
	var out []string
	def := slices.Contains(differs, "default")
	if def && from.DefaultValue != nil { // first, as the old default may not convert
		out = append(out, alter+" DROP DEFAULT;")
	}
	if slices.Contains(differs, "type") {
		stmt := alter + " TYPE " + typ
		if d.Change.TypeUsing {
			stmt += " USING " + q.QuoteIdentifier(from.Name) + "::" + typ
		}
		out = append(out, stmt+";")
	}
	if slices.Contains(differs, "required") {
		verb := "DROP"
		if !to.Nullable {
			verb = "SET"
		}
		out = append(out, alter+" "+verb+" NOT NULL;")
	}
	if def && to.DefaultValue != nil {
		out = append(out, alter+" SET DEFAULT "+*to.DefaultValue+";")
	}
	return out
}

// KindOf is the portable kind closest to f's type, which decides how its default is written.
func KindOf(f Field) ColumnKind {
	switch f.Type {
	case FieldTypeSmallint, FieldTypeInteger, FieldTypeBigint, FieldTypeSerial, FieldTypeBigserial:
		return KindInteger
	case FieldTypeNumeric, FieldTypeReal, FieldTypeDoublePrecision:
		return KindDecimal
	case FieldTypeBoolean:
		return KindBoolean
	case FieldTypeDate:
		return KindDate
	case FieldTypeTimestamp, FieldTypeTimestamptz:
		return KindDateTime
	case FieldTypeJSON, FieldTypeJSONB:
		return KindJSON
	case FieldTypeUUID:
		return KindUUID
	}
	return KindText
}

// DropForeignKeySQL drops the foreign key r by its constraint name.
func DropForeignKeySQL(q Quoter, d EditDialect, t Table, r Relation) string {
	return "ALTER TABLE " + q.QuoteTable(t) + " DROP " + d.Change.DropForeignKey + " " + q.QuoteIdentifier(r.ConstraintName) + ";"
}

// AddForeignKeySQL makes the existing column col reference r.
func AddForeignKeySQL(q Quoter, t Table, col string, r *Reference) string {
	return "ALTER TABLE " + q.QuoteTable(t) + " ADD FOREIGN KEY (" + q.QuoteIdentifier(col) + ") " + references(q, r) + ";"
}

// CreateIndexSQL indexes cols of t, in order, under name.
func CreateIndexSQL(q Quoter, t Table, name string, cols []string, unique bool) string {
	kind := "INDEX"
	if unique {
		kind = "UNIQUE INDEX"
	}
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = q.QuoteIdentifier(c)
	}
	return "CREATE " + kind + " " + q.QuoteIdentifier(name) + " ON " + q.QuoteTable(t) + " (" + strings.Join(quoted, ", ") + ");"
}

// DropIndexSQL drops t's index name.
func DropIndexSQL(q Quoter, d EditDialect, t Table, name string) string {
	if d.Change.DropIndexOn {
		return "DROP INDEX " + q.QuoteIdentifier(name) + " ON " + q.QuoteTable(t) + ";"
	}
	return "DROP INDEX " + q.QuoteTable(Table{Name: name, Schema: t.Schema}) + ";"
}

// DropUniqueSQL drops one of t's unique keys: a constraint as one, a unique index as an index.
// DropPrimaryKeyAction is the ALTER TABLE action dropping t's primary key.
func DropPrimaryKeyAction(q Quoter, d EditDialect, t Table) (string, error) {
	switch {
	case d.Change.DropPrimaryKey:
		return "DROP PRIMARY KEY", nil
	case t.PrimaryKeyName == "":
		return "", fmt.Errorf("the primary key of %s has no name to remove it by", t.Name)
	}
	return "DROP CONSTRAINT " + q.QuoteIdentifier(t.PrimaryKeyName), nil
}

// AddPrimaryKeyAction is the ALTER TABLE action making cols t's primary key.
func AddPrimaryKeyAction(q Quoter, cols []string) string {
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = q.QuoteIdentifier(c)
	}
	return "ADD PRIMARY KEY (" + strings.Join(quoted, ", ") + ")"
}

// DropCheckSQL drops t's check c by its name.
func DropCheckSQL(q Quoter, d EditDialect, t Table, c Check) (string, error) {
	if d.Change.DropCheck == "" || c.Name == "" {
		return "", fmt.Errorf("the check %s can't be removed without rebuilding %s", c.Expr, t.Name)
	}
	return "ALTER TABLE " + q.QuoteTable(t) + " DROP " + d.Change.DropCheck + " " + q.QuoteIdentifier(c.Name) + ";", nil
}

// AddCheckSQL adds check c, in its dialect's SQL, to t.
func AddCheckSQL(q Quoter, t Table, c Check) string {
	name := ""
	if c.Name != "" {
		name = "CONSTRAINT " + q.QuoteIdentifier(c.Name) + " "
	}
	return "ALTER TABLE " + q.QuoteTable(t) + " ADD " + name + "CHECK (" + c.Expr + ");"
}

func DropUniqueSQL(q Quoter, d EditDialect, t Table, k UniqueKey) (string, error) {
	if !k.Constraint {
		return DropIndexSQL(q, d, t, k.Name), nil
	}
	if d.Change.DropUniqueConstraint == "" {
		return "", fmt.Errorf("%s: this database can't remove a UNIQUE written into the table without rebuilding it", k.Name)
	}
	return "ALTER TABLE " + q.QuoteTable(t) + " DROP " + d.Change.DropUniqueConstraint + " " + q.QuoteIdentifier(k.Name) + ";", nil
}
