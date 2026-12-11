package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/knnedy/nexusql/internal/sqlscan"
)

type ProviderKind string

const (
	ProviderKindPostgres ProviderKind = "postgres"
	ProviderKindMySQL    ProviderKind = "mysql"
	ProviderKindSQLite   ProviderKind = "sqlite"
)

func DetectProviderKind(uri string) (ProviderKind, error) {
	switch {
	case strings.HasPrefix(uri, "postgres://"), strings.HasPrefix(uri, "postgresql://"):
		return ProviderKindPostgres, nil
	case strings.HasPrefix(uri, "mysql://"):
		return ProviderKindMySQL, nil
	case strings.HasPrefix(uri, "sqlite://"):
		return ProviderKindSQLite, nil
	default:
		return "", fmt.Errorf("unsupported or unrecognised URI scheme: %s", RedactURI(uri))
	}
}

func (k ProviderKind) Validate() error {
	switch k {
	case ProviderKindPostgres, ProviderKindMySQL, ProviderKindSQLite:
		return nil
	default:
		return fmt.Errorf("unsupported provider: %s", k)
	}
}

// SeedTx is an open seeding transaction. Each Insert runs in its own
// savepoint, so a row the database rejects leaves the transaction usable.
type SeedTx interface {
	// Insert adds a row of t, converting values like cell edits (nil: NULL),
	// and returns the database-assigned values of the auto fields, in order.
	Insert(ctx context.Context, t Table, fields []Field, values []*string, auto []Field) ([]string, error)
	// Update sets fields on the row matching every key column.
	Update(ctx context.Context, t Table, key []KeyValue, fields []Field, values []*string) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// Provider is implemented once per database engine (postgres, mysql, sqlite).
// Each implementation owns its own driver connection and translates its
// native SQL dialect and type system into the canonical shapes in types.go.
// QueryResult is the outcome of console SQL.
type QueryResult struct {
	Columns      []string
	ColumnTypes  []string // per column, as the database names it, lower case; "" if unknown
	Rows         [][]any  // values in column order; two columns may share a name
	RowsAffected int64
	IsWrite      bool
	Truncated    bool // more rows existed beyond the cap
	// More holds the last statement's further result sets (a MySQL CALL), each capped alone.
	More []QueryResult
}

// Records keys each row by column name, for results whose names are unique.
func (r QueryResult) Records() []map[string]any {
	out := make([]map[string]any, len(r.Rows))
	for i, row := range r.Rows {
		out[i] = make(map[string]any, len(r.Columns))
		for j, col := range r.Columns {
			out[i][col] = row[j]
		}
	}
	return out
}

// ScriptOptions shape one console run.
type ScriptOptions struct {
	MaxRows  int  // rows returned from the last statement; 0 means no cap
	ReadOnly bool // the database itself refuses every write in the run
	// Schema resolves unqualified names in that schema for this run only; "" keeps the default.
	Schema string
}

// KeyValue pins one primary-key column of a row.
type KeyValue struct {
	Field Field
	Value string
}

// ColumnValue is one column of a new row, as the grid's text; a nil Value writes NULL.
type ColumnValue struct {
	Field Field
	Value *string
}

// ErrRowNotFound means no row matched the key of an update.
var ErrRowNotFound = errors.New("no row matches the key")

// RowsRequest selects one page of an introspected table.
type RowsRequest struct {
	Table   Table
	Limit   int
	Offset  int
	Sort    *Field // nil leaves the order to the database
	SortDir SortDir
	Search  string   // case-insensitive match on the table's text columns
	Filters []Filter // all must hold, as well as Search
	// After holds the previous page's last values of OrderFields, as text; when
	// set, the page continues after them (keyset) and Offset is ignored.
	After []string
}

// FilterOp compares a column with a filter's values.
type FilterOp string

const (
	FilterEq         FilterOp = "eq"
	FilterNe         FilterOp = "ne"
	FilterLt         FilterOp = "lt"
	FilterLte        FilterOp = "lte"
	FilterGt         FilterOp = "gt"
	FilterGte        FilterOp = "gte"
	FilterContains   FilterOp = "contains"   // case-insensitive
	FilterStartsWith FilterOp = "startsWith" // case-insensitive
	FilterIsNull     FilterOp = "isNull"
	FilterNotNull    FilterOp = "notNull"
	FilterIn         FilterOp = "in"
)

// Filter is one condition on an introspected column. Values holds one value,
// none for the null tests, or one or more for FilterIn; all are text.
type Filter struct {
	Field  Field
	Op     FilterOp
	Values []string
}

type Provider interface {
	Kind() ProviderKind

	IntrospectSchema(ctx context.Context, schema string) (*Schema, error)
	// Schemas lists the schemas holding tables or views, and the default one; nil where a
	// connection has a single schema (SQLite). MySQL lists the server's databases.
	Schemas(ctx context.Context) ([]SchemaName, error)

	// Row methods take introspected tables and fields only; callers resolve
	// client input against the schema first, so providers never see raw names.
	FetchRows(ctx context.Context, req RowsRequest) (columns []string, rows []map[string]any, err error)
	// CountRows counts the rows matching req's search and filters.
	CountRows(ctx context.Context, req RowsRequest) (int64, error)
	// RowCounts sizes tables cheaply, keyed by name; large ones are estimated or capped.
	RowCounts(ctx context.Context, tables []Table) (map[string]RowCount, error)
	// UpdateRow sets target on the row matching every key column; a nil value
	// writes NULL. It returns ErrRowNotFound when no row matches.
	UpdateRow(ctx context.Context, t Table, key []KeyValue, target Field, value *string) error
	// InsertRow adds a row with values; columns left out take their default. It returns the
	// new row's primary-key columns, read back from the database (empty without a key).
	InsertRow(ctx context.Context, t Table, values []ColumnValue) (map[string]any, error)
	// DeleteRows deletes the row matching each full key, all or none: ErrRowNotFound when
	// any key matches no row.
	DeleteRows(ctx context.Context, t Table, keys [][]KeyValue) error

	// Syntax is the dialect's lexical rules, for splitting console SQL.
	Syntax() sqlscan.Syntax
	// ExecuteScript runs stmts in order in one session that ends with the call;
	// rows come from the last statement.
	ExecuteScript(ctx context.Context, stmts []sqlscan.Statement, opts ScriptOptions) (QueryResult, error)

	BeginSeedTx(ctx context.Context) (SeedTx, error)
	// Explain asks how the database runs st; measuring runs it read-only.
	Explain(ctx context.Context, st sqlscan.Statement, opts ExplainOptions) (Plan, error)

	// Editing is how the dialect writes the schema editor's CREATE TABLE and ADD COLUMN.
	Editing() EditDialect

	// QuoteIdentifier quotes a single identifier (column or table name)
	// per the provider's SQL dialect — double quotes for Postgres/SQLite,
	// backticks for MySQL.
	QuoteIdentifier(name string) string

	// QuoteTable quotes a table name, including its schema qualifier when
	// the provider uses one (Postgres). Providers with no schema concept
	// (MySQL, SQLite) ignore Table.Schema and behave like QuoteIdentifier.
	QuoteTable(t Table) string

	// DefaultSchema is the schema unqualified names resolve in: "public" on Postgres, the
	// URI's database on MySQL, "" on SQLite, which has one.
	DefaultSchema() string
	// ChosenSchema is the schema the connection itself names, which the studio opens on even
	// when empty: the URI's database on MySQL; "" where none is named.
	ChosenSchema() string

	Close()
}

// Connection wraps a live Provider implementation for the active session.
type Connection struct {
	Impl Provider
	Kind ProviderKind
	URI  string
}

// Options limit what a connection may open.
type Options struct {
	// FileRoot confines file-backed databases to this directory ("" leaves them anywhere).
	FileRoot string
	// NoFiles refuses file-backed databases; in-memory ones stay available.
	NoFiles bool
	// CreateFile makes a new, empty database file; without it only existing files open.
	CreateFile bool
}

// Confined reports whether file access is restricted.
func (o Options) Confined() bool { return o.NoFiles || o.FileRoot != "" }

// ErrCannotCreate is returned when asked to create a database a provider can only open.
var ErrCannotCreate = errors.New("only SQLite databases can be created here; create this one on its server, then connect")

type providerConstructor func(ctx context.Context, uri string, opts Options) (Provider, error)

var registry = map[ProviderKind]providerConstructor{}

// Register makes a provider constructor available to Connect. Provider
// packages call this from an init() function so that db never needs to
// import them directly, avoiding an import cycle.
func Register(kind ProviderKind, constructor providerConstructor) {
	registry[kind] = constructor
}

func Connect(ctx context.Context, uri string, opts Options) (*Connection, error) {
	kind, err := DetectProviderKind(uri)
	if err != nil {
		return nil, err
	}

	constructor, ok := registry[kind]
	if !ok {
		return nil, fmt.Errorf("provider not yet supported: %s", kind)
	}

	impl, err := constructor(ctx, uri, opts)
	if err != nil {
		return nil, err
	}

	return &Connection{
		Impl: impl,
		Kind: kind,
		URI:  uri,
	}, nil
}

func (c *Connection) Close() {
	if c.Impl != nil {
		c.Impl.Close()
	}
}
