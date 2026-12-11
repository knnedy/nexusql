//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/db/postgres"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

func TestConformance(t *testing.T) {
	dbtest.Run(t, dbtest.Harness{
		Triggers: dbtest.Triggers{
			Tables: []string{`CREATE TABLE counted (id INTEGER PRIMARY KEY, n INTEGER, note TEXT)`,
				`CREATE TABLE count_log (id SERIAL PRIMARY KEY, what TEXT)`},
			Setup: []string{
				`CREATE FUNCTION touch() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN NEW.note := 'touched'; RETURN NEW; END $$`,
				`CREATE FUNCTION log_it() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN INSERT INTO count_log (what) VALUES (TG_OP); RETURN NULL; END $$`,
				`CREATE TRIGGER counted_touch BEFORE UPDATE ON counted FOR EACH ROW EXECUTE FUNCTION touch()`,
				`CREATE TRIGGER counted_log AFTER INSERT OR DELETE ON counted FOR EACH ROW EXECUTE FUNCTION log_it()`,
			},
			Want:     map[string]string{"counted_touch": "BEFORE UPDATE", "counted_log": "AFTER INSERT OR DELETE"},
			Logged:   1,
			Function: true,
			View: []string{`CREATE VIEW counted_view AS SELECT id, n FROM counted`,
				`CREATE FUNCTION add_counted() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN INSERT INTO counted (id, n) VALUES (NEW.id, NEW.n); RETURN NEW; END $$`,
				`CREATE TRIGGER counted_view_add INSTEAD OF INSERT ON counted_view FOR EACH ROW EXECUTE FUNCTION add_counted()`},
		},
		Materialized: []string{
			`CREATE TABLE books (id INTEGER PRIMARY KEY, title VARCHAR(80) NOT NULL, price INTEGER NOT NULL)`,
			`CREATE MATERIALIZED VIEW top_books AS SELECT id, title FROM books WHERE price > 20`,
			`CREATE UNIQUE INDEX top_books_id ON top_books (id)`,
			`CREATE MATERIALIZED VIEW empty_books AS SELECT id FROM books WITH NO DATA`,
		},
		RowStatements: []string{"(SELECT email FROM users) UNION (SELECT 'x')"},
		Collation: dbtest.Collation{Want: "C", Setup: []string{`CREATE TABLE sorted (id INTEGER PRIMARY KEY,
			code VARCHAR(20) COLLATE "C", plain VARCHAR(20))`}},
		Schemas: dbtest.Schemas{Setup: []string{
			`CREATE SCHEMA app`, `CREATE SCHEMA bare`,
			`CREATE TABLE app.invoices (id integer PRIMARY KEY, total numeric)`,
			`INSERT INTO app.invoices VALUES (1, 9.5)`,
		}},
		Sequences: dbtest.Sequences{Draws: "invoice_no", Setup: []string{
			`CREATE SEQUENCE invoice_no AS integer START WITH 1000 INCREMENT BY 5 MINVALUE 10 MAXVALUE 99999 CACHE 3 CYCLE`,
			`CREATE SEQUENCE ticket_no`,
			`CREATE TABLE numbered (id serial PRIMARY KEY, no integer DEFAULT nextval('invoice_no'))`,
			`CREATE TABLE ided (id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY)`,
		}, Want: []db.Sequence{
			{Name: "invoice_no", Type: "integer", Start: 1000, Increment: 5, Min: 10, Max: 99999, Cache: 3, Cycle: true},
			{Name: "ticket_no", Type: "bigint", Start: 1, Increment: 1, Min: 1, Max: math.MaxInt64, Cache: 1},
		}},
		Comments: []string{
			`CREATE TABLE noted (id INTEGER PRIMARY KEY, title VARCHAR(40))`,
			`COMMENT ON COLUMN noted.title IS 'Shown on the shelf; it''s kept short'`,
		},
		URI: func(t *testing.T) string { return dbtest.PostgresDB(t) },
		Connect: func(t *testing.T, uri string) db.Provider {
			p, err := postgres.Connect(context.Background(), uri)
			if err != nil {
				t.Fatalf("connect: %v", err)
			}
			t.Cleanup(p.Close)
			return p
		},
		Open: func(t *testing.T) db.Provider {
			p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
			if err != nil {
				t.Fatalf("connect: %v", err)
			}
			t.Cleanup(p.Close)
			return p
		},
		Schema: []string{
			`CREATE TABLE users (id SERIAL PRIMARY KEY, email TEXT NOT NULL, name TEXT)`,
			`CREATE TABLE posts (
				id SERIAL PRIMARY KEY,
				user_id INTEGER NOT NULL REFERENCES users(id),
				title TEXT NOT NULL
			)`,
		},
		Filters: dbtest.Filters{
			Setup: []string{
				`CREATE TYPE mood AS ENUM ('happy', 'sad', 'meh')`,
				`CREATE TABLE moods (id SERIAL PRIMARY KEY, mood mood NOT NULL)`,
				`INSERT INTO moods (mood) VALUES ('happy'), ('sad'), ('happy')`,
			},
		},
		Plans: dbtest.Plans{Costs: true, Measure: true},
		Dump: dbtest.Dump{Setup: []string{
			`INSERT INTO identity_key (v) VALUES ('a'), ('b')`,
			`CREATE TABLE listed (id SERIAL PRIMARY KEY, tags TEXT[], grid INT[][], took INTERVAL, at TIME)`,
			`INSERT INTO listed (tags, grid, took, at) VALUES (ARRAY['a b', 'say "hi"', NULL, 'back\slash'], '{{1,2},{3,4}}', '1 day 02:03:04', '10:11:12')`,
		}},
		Values: dbtest.Values{
			Setup: []string{
				`CREATE TABLE vals (id INT PRIMARY KEY, big BIGINT, small INT, amount NUMERIC(30,6),
					fl DOUBLE PRECISION, ts TIMESTAMP, tstz TIMESTAMPTZ, d DATE, js JSONB, bin BYTEA,
					flag BOOLEAN, u UUID, blank TEXT)`,
				`INSERT INTO vals VALUES (1, 9007199254740993, 42, 12345678901234567.123456, 'NaN',
					'2026-01-02 03:04:05.5', '2026-01-02 03:04:05+03', '2026-01-02', '{"a": 1}',
					'\xdeadbeef', true, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', NULL)`,
			},
			Want: map[string]string{
				"big": `"9007199254740993"`, "small": `42`, "amount": `"12345678901234567.123456"`,
				"fl": `"NaN"`, "ts": `"2026-01-02T03:04:05.5"`, "tstz": `"2026-01-02T00:04:05Z"`,
				"d": `"2026-01-02"`, "js": `{"a":1}`, "bin": `"\\xdeadbeef"`, "flag": `true`,
				"u": `"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"`, "blank": `null`,
			},
		},
		Export: dbtest.Export{
			// TypeORM writes CURRENT_TIMESTAMP as now() and casts numeric defaults to
			// the column type; both mean the same.
			TypeORMLimits: func(want, _ *db.Schema) {
				dbtest.EachField(want, func(t *db.Table, f *db.Field) {
					switch {
					case f.DefaultValue != nil && *f.DefaultValue == "CURRENT_TIMESTAMP":
						*f.DefaultValue = "now()"
					case f.DefaultValue != nil && f.NativeType == "smallint":
						v := strings.Replace(*f.DefaultValue, "::integer", "::smallint", 1)
						f.DefaultValue = &v
					}
				})
			},
			Setup: []string{
				`CREATE TYPE task_status AS ENUM ('todo', 'in progress', 'done')`,
				`CREATE TABLE users (id SERIAL PRIMARY KEY, email VARCHAR(255) NOT NULL UNIQUE, name TEXT,
					created_at TIMESTAMPTZ NOT NULL DEFAULT now(), joined TIMESTAMP(3) DEFAULT CURRENT_TIMESTAMP,
					active BOOLEAN NOT NULL DEFAULT true, settings JSONB DEFAULT '{}', uid UUID NOT NULL DEFAULT gen_random_uuid(),
					visits SMALLINT NOT NULL DEFAULT -1)`,
				`CREATE TABLE posts (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
					author_id INTEGER NOT NULL REFERENCES users (id), editor_id INTEGER REFERENCES users (id),
					title VARCHAR(200) NOT NULL DEFAULT 'it''s "new"', status task_status NOT NULL DEFAULT 'todo',
					body BYTEA, score NUMERIC(10,2) DEFAULT 1.50, ratio REAL, published_on DATE, span INTERVAL)`,
				"COMMENT ON COLUMN users.email IS 'Where receipts go; it''s unique.\nKept lower case, \\ trimmed.'",
				`CREATE INDEX posts_title_idx ON posts (title)`,
				`CREATE FUNCTION trim_title() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.title := btrim(NEW.title); RETURN NEW; END $$`,
				`CREATE TRIGGER posts_trim BEFORE INSERT OR UPDATE ON posts FOR EACH ROW EXECUTE FUNCTION trim_title()`,
				`CREATE TRIGGER posts_retrim BEFORE UPDATE OF title ON posts FOR EACH ROW EXECUTE FUNCTION trim_title()`, // one function, two triggers
				`CREATE INDEX by_author ON posts (author_id, published_on)`,
				`CREATE INDEX posts_recent ON posts (published_on DESC, id)`,
				`CREATE UNIQUE INDEX posts_title_lower ON posts ((lower(title)))`,
				`CREATE UNIQUE INDEX posts_live_title ON posts (title) WHERE published_on IS NOT NULL`,
				`CREATE TABLE categories (id SERIAL PRIMARY KEY, parent_id INTEGER REFERENCES categories (id), slug VARCHAR(40) COLLATE "C" NOT NULL,
					UNIQUE (parent_id, slug))`,
				`CREATE TABLE tags (code VARCHAR(20) PRIMARY KEY, label TEXT)`,
				`CREATE TABLE post_tags (post_id BIGINT NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
					tag_code VARCHAR(20) NOT NULL REFERENCES tags (code), PRIMARY KEY (post_id, tag_code))`,
				`CREATE TABLE regions (country CHAR(2), code VARCHAR(10), PRIMARY KEY (country, code))`,
				`CREATE TABLE standings (season INTEGER NOT NULL, team INTEGER NOT NULL, points INTEGER, PRIMARY KEY (team, season))`,
				`CREATE TABLE offices (id INTEGER PRIMARY KEY, country CHAR(2) NOT NULL, code VARCHAR(10) NOT NULL,
					FOREIGN KEY (country, code) REFERENCES regions (country, code) ON DELETE CASCADE ON UPDATE CASCADE)`,
				`CREATE TABLE invites (id INTEGER GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY, email VARCHAR(255) REFERENCES users (email) ON DELETE SET NULL)`,
				`CREATE TABLE "order items" (id SERIAL PRIMARY KEY, "unit price" REAL, qty INTEGER NOT NULL CHECK (qty > 0), note VARCHAR(20), tag VARCHAR(20) DEFAULT 'at :noon', "line total" REAL GENERATED ALWAYS AS ("unit price" * qty) STORED, doubled INTEGER GENERATED ALWAYS AS (qty * 2) VIRTUAL, CONSTRAINT note_set CHECK (note <> 'it''s'), CONSTRAINT tag_set CHECK (tag <> ':x'))`,
				`CREATE SEQUENCE order_no AS integer START WITH 1000 INCREMENT BY 5 CACHE 10`,
				`CREATE TABLE audit_log (at TIMESTAMP, msg TEXT)`,
				`CREATE VIEW b_open_posts AS SELECT id, title AS "post title", status FROM posts WHERE status <> 'done' AND title NOT LIKE '%draft%'`,
				`CREATE VIEW a_open_titles AS SELECT "post title" FROM b_open_posts`,
				`CREATE MATERIALIZED VIEW c_open_counts AS SELECT status, count(*) AS posts FROM b_open_posts GROUP BY status`,
				`CREATE UNIQUE INDEX c_open_counts_status ON c_open_counts (status)`,
			},
		},
		Columns: dbtest.Columns{
			Setup: []string{`CREATE TABLE d (id SERIAL PRIMARY KEY, title VARCHAR(20) DEFAULT 'it''s',
				n INTEGER DEFAULT 5, at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, price DECIMAL(10,2) DEFAULT 1.50)`},
			Want: map[string][2]string{
				"id": {"integer", "nextval('d_id_seq'::regclass)"}, "title": {"character varying(20)", "'it''s'::character varying"},
				"n": {"integer", "5"}, "at": {"timestamp without time zone", "CURRENT_TIMESTAMP"},
				"price": {"numeric(10,2)", "1.50"},
			},
		},
		Seed: dbtest.Seed{
			Setup: []string{
				`CREATE TABLE files (id SERIAL PRIMARY KEY, data BYTEA NOT NULL)`,
				`CREATE TABLE flags (id SERIAL PRIMARY KEY, on_off BOOLEAN NOT NULL UNIQUE)`,
				`CREATE TABLE scores (id SERIAL PRIMARY KEY, n INTEGER NOT NULL CHECK (n BETWEEN 1 AND 50))`,
				`CREATE TYPE task_status AS ENUM ('todo', 'doing', 'done')`,
				`CREATE TABLE tasks (id SERIAL PRIMARY KEY, status task_status NOT NULL)`,
				`CREATE TABLE categories (id SERIAL PRIMARY KEY, parent_id INTEGER REFERENCES categories (id))`,
				`CREATE TABLE teams (id SERIAL PRIMARY KEY, captain_id INTEGER)`,
				`CREATE TABLE players (id SERIAL PRIMARY KEY, team_id INTEGER NOT NULL REFERENCES teams (id))`,
				`ALTER TABLE teams ADD FOREIGN KEY (captain_id) REFERENCES players (id)`,
				`CREATE TABLE memberships (player_id INTEGER NOT NULL REFERENCES players (id),
					team_id INTEGER NOT NULL REFERENCES teams (id), PRIMARY KEY (player_id, team_id))`,
				`CREATE TABLE regions (country VARCHAR(40), code VARCHAR(40), PRIMARY KEY (country, code))`,
				`CREATE TABLE offices (id SERIAL PRIMARY KEY, country VARCHAR(40) NOT NULL, code VARCHAR(40) NOT NULL,
					FOREIGN KEY (country, code) REFERENCES regions (country, code))`,
			},
		},
		Keys: dbtest.Keys{
			Setup: []string{
				`CREATE TABLE parent (a INTEGER, b INTEGER, PRIMARY KEY (a, b))`,
				`CREATE TABLE child (id INTEGER PRIMARY KEY, pa INTEGER, pb INTEGER,
					FOREIGN KEY (pa, pb) REFERENCES parent (a, b))`,
				`CREATE TABLE identity_key (id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, v TEXT)`,
				`CREATE TABLE serial_key (id SERIAL PRIMARY KEY, v TEXT)`,
				`CREATE TABLE identity_default (id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY)`,
				// Same constraint name on two tables must not cross-flag columns.
				`CREATE TABLE twin_a (x INT, y INT, CONSTRAINT twin PRIMARY KEY (x))`,
				`CREATE TABLE twin_b (x INT, y INT, CONSTRAINT twin FOREIGN KEY (x) REFERENCES twin_a (x))`,
			},
			Auto: map[string]bool{
				"identity_key.id": true, "serial_key.id": true, "child.id": false, "parent.a": false,
			},
			PK: map[string]bool{"twin_a.x": true, "twin_b.x": false},
			Identity: map[string]db.Identity{
				"identity_key.id": db.IdentityAlways, "identity_default.id": db.IdentityByDefault, "serial_key.id": "",
			},
		},
	})
}

func TestTruncatedQueryStopsReading(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)

	start := time.Now()
	res, err := dbtest.Script(context.Background(), p, "SELECT generate_series(1, 50000000) AS g", 5) // streams; FROM would materialize
	if err != nil || len(res.Rows) != 5 || !res.Truncated {
		t.Fatalf("got %d rows truncated=%v err=%v", len(res.Rows), res.Truncated, err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("took %s: the remaining rows were read instead of abandoned", d)
	}
	if _, err := dbtest.Script(context.Background(), p, "SELECT 1", 0); err != nil {
		t.Fatalf("pool unusable after truncation: %v", err)
	}
}

// pgxpool already drops connections released mid-transaction; settings it keeps.
func TestRunLeavesNoSettingsBehind(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	ctx := context.Background()

	if _, err := dbtest.Script(ctx, p, "SET application_name = 'leaked'", 0); err != nil {
		t.Fatal(err)
	}
	res, err := dbtest.Script(ctx, p,
		"SELECT count(*) AS n FROM pg_stat_activity WHERE application_name = 'leaked'", 0)
	if err != nil || fmt.Sprint(res.Records()[0]["n"]) != "0" {
		t.Fatalf("sessions still carrying the setting: %v (err %v), want 0", res.Rows, err)
	}
}

func TestReturningRows(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	res, err := dbtest.Script(context.Background(), p,
		"CREATE TABLE ret (id serial PRIMARY KEY, v text); INSERT INTO ret (v) VALUES ('a'), ('b') RETURNING id", 0)
	if err != nil || len(res.Rows) != 2 || !res.IsWrite {
		t.Fatalf("got %+v err %v, want the 2 returned ids", res, err)
	}
}

func TestReadOnlyCannotBeLeft(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	ctx := context.Background()
	for _, sql := range []string{
		"SET TRANSACTION READ WRITE; CREATE TABLE escaped_a (x int)",
		"COMMIT; CREATE TABLE escaped_b (x int)",
		"SELECT set_config('default_transaction_read_only', 'off', false); COMMIT; BEGIN; CREATE TABLE escaped_c (x int)",
	} {
		_, err := p.ExecuteScript(ctx, sqlscan.Split(sql, p.Syntax()), db.ScriptOptions{ReadOnly: true})
		if err == nil {
			t.Errorf("%q succeeded in read-only mode", sql)
		}
	}
	res, err := dbtest.Script(ctx, p, "SELECT count(*) AS n FROM pg_tables WHERE tablename LIKE 'escaped_%'", 0)
	if err != nil || fmt.Sprint(res.Records()[0]["n"]) != "0" {
		t.Fatalf("tables made in read-only mode: %v (err %v)", res.Rows, err)
	}
}

func TestOneStatementPerMessage(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	// What a mis-split would hand the provider: two statements as one.
	stmts := []sqlscan.Statement{{Text: "SELECT 1; CREATE TABLE smuggled (x int)", Write: true}}
	if _, err := p.ExecuteScript(context.Background(), stmts, db.ScriptOptions{}); err == nil {
		t.Fatal("two statements ran from one message")
	}
}

func TestStatementsThatMayReturnRows(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	for _, c := range []struct {
		name, sql, column, first string
		rows                     int
	}{
		{"CALL returns INOUT parameters", `CREATE PROCEDURE double_it(INOUT n int) LANGUAGE plpgsql AS $$
			BEGIN n := n * 2; END $$; CALL double_it(21)`, "n", "42", 1},
		{"FETCH reads a cursor", `BEGIN; DECLARE c CURSOR FOR SELECT g FROM generate_series(1, 5) g;
			FETCH 2 FROM c`, "g", "1", 2},
		{"EXECUTE runs a prepared SELECT", "PREPARE q AS SELECT 7 AS seven; EXECUTE q", "seven", "7", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, err := dbtest.Script(context.Background(), p, c.sql, 0)
			if err != nil {
				t.Fatal(err)
			}
			if !res.IsWrite || len(res.Columns) != 1 || res.Columns[0] != c.column || len(res.Rows) != c.rows ||
				fmt.Sprint(res.Rows[0][0]) != c.first {
				t.Fatalf("got %+v, want %d %s rows starting %s, as a write", res, c.rows, c.column, c.first)
			}
		})
	}
	t.Run("CALL without parameters still runs", func(t *testing.T) {
		res, err := dbtest.Script(context.Background(), p, `CREATE TABLE hits (n int);
			CREATE PROCEDURE hit() LANGUAGE sql AS $$ INSERT INTO hits VALUES (1) $$; CALL hit()`, 0)
		if err != nil || !res.IsWrite || len(res.Columns) != 0 {
			t.Fatalf("got %+v err %v, want a write with no columns", res, err)
		}
		res, _ = dbtest.Script(context.Background(), p, "SELECT count(*) AS n FROM hits", 0)
		if fmt.Sprint(res.Records()[0]["n"]) != "1" {
			t.Fatalf("procedure did not run: %+v", res)
		}
	})
}

func TestKeysIntoOtherSchemasAreLeftOut(t *testing.T) {
	ctx := context.Background()
	p, err := postgres.Connect(ctx, dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	// billing.users shares its name with public.users; a line to it would land on the wrong table.
	if _, err := dbtest.Script(ctx, p, `CREATE SCHEMA billing;
		CREATE TABLE billing.users (id int PRIMARY KEY);
		CREATE TABLE users (id int PRIMARY KEY);
		CREATE TABLE orders (id int PRIMARY KEY,
			buyer int REFERENCES billing.users (id), owner int REFERENCES users (id))`, 0); err != nil {
		t.Fatal(err)
	}
	sch, err := p.IntrospectSchema(ctx, "public")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range sch.Relations {
		got = append(got, r.SourceTable+"."+r.SourceField+"->"+r.TargetTable)
	}
	if fmt.Sprint(got) != "[orders.owner->users]" {
		t.Fatalf("relations = %v, want only the key into this schema", got)
	}
	tbl, _ := sch.Table("orders")
	if f, _ := tbl.Field("buyer"); !f.IsForeignKey {
		t.Error("buyer lost its foreign key flag")
	}
}

func TestLargeTablesUseTheDatabaseEstimate(t *testing.T) {
	ctx := context.Background()
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	sql := "CREATE TABLE heap (n int); INSERT INTO heap VALUES (1);" + strings.Repeat("INSERT INTO heap SELECT n FROM heap;", 15) + "ANALYZE heap"
	if _, err := dbtest.Script(ctx, p, sql, 0); err != nil {
		t.Fatal(err)
	}
	schema, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.RowCounts(ctx, schema.Tables)
	if err != nil {
		t.Fatal(err)
	}
	// 32,768 rows; statistics are sampled, so only roughly.
	if c := got["heap"]; c.Kind != db.CountEstimate || c.Rows < 20_000 || c.Rows > 50_000 {
		t.Errorf("heap = %+v, want an estimate near 32768", c)
	}
}

func TestConnectNamesTheReason(t *testing.T) {
	good, err := url.Parse(dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	badPassword, noDatabase := *good, *good
	badPassword.User = url.UserPassword(good.User.Username(), "wrong")
	noDatabase.Path = "/no_such_db"
	for _, c := range []struct {
		uri  string
		want db.ConnectReason
	}{{badPassword.String(), db.ReasonAuth}, {noDatabase.String(), db.ReasonNoDatabase}} {
		_, err := postgres.Connect(context.Background(), c.uri)
		var ce *db.ConnectError
		if !errors.As(err, &ce) || ce.Reason != c.want {
			t.Errorf("%s: %v, want reason %q", c.want, err, c.want)
		}
	}
}

// A key into another schema is not a relation of this one, but it is kept, naming its schema.
func TestKeysIntoOtherSchemasAreKeptAside(t *testing.T) {
	ctx := context.Background()
	p, err := postgres.Connect(ctx, dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	// billing.users shares its name with users here; a line to it would land on the wrong table.
	if _, err := dbtest.Script(ctx, p, `CREATE SCHEMA billing;
		CREATE TABLE billing.users (id int PRIMARY KEY);
		CREATE TABLE users (id int PRIMARY KEY);
		CREATE TABLE orders (id int PRIMARY KEY,
			buyer int, CONSTRAINT orders_buyer FOREIGN KEY (buyer) REFERENCES billing.users (id) ON DELETE SET NULL,
			owner int REFERENCES users (id))`, 0); err != nil {
		t.Fatal(err)
	}
	sch, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if len(sch.Relations) != 1 || sch.Relations[0].SourceField != "owner" {
		t.Fatalf("relations = %+v, want only the key into this schema", sch.Relations)
	}
	want := db.Relation{ConstraintName: "orders_buyer", SourceTable: "orders", SourceField: "buyer",
		TargetSchema: "billing", TargetTable: "users", TargetField: "id",
		SourceFields: []string{"buyer"}, TargetFields: []string{"id"}, OnDelete: db.SetNull, OnUpdate: db.NoAction}
	if len(sch.Outside) != 1 || !reflect.DeepEqual(sch.Outside[0], want) {
		t.Fatalf("outside = %+v, want %+v", sch.Outside, want)
	}
	tbl, _ := sch.Table("orders")
	if f, _ := tbl.Field("buyer"); !f.IsForeignKey {
		t.Error("buyer lost its foreign key flag")
	}
}

// A chosen id below the sequence must not wind it back onto deleted rows' ids.
func TestChosenIDNeverWindsNumberingBack(t *testing.T) {
	p, err := postgres.Connect(context.Background(), dbtest.PostgresDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	ctx := context.Background()
	if _, err := dbtest.Script(ctx, p, "CREATE TABLE numbered (id serial PRIMARY KEY, v text); INSERT INTO numbered (v) VALUES ('a'), ('b'), ('c'); DELETE FROM numbered WHERE id > 1", 0); err != nil {
		t.Fatal(err)
	}
	sch, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := sch.Table("numbered")
	var id db.Field
	for _, f := range tbl.Fields {
		if f.Name == "id" {
			id = f
		}
	}
	two := "2"
	if _, err := p.InsertRow(ctx, tbl, []db.ColumnValue{{Field: id, Value: &two}}); err != nil {
		t.Fatal(err)
	}
	key, err := p.InsertRow(ctx, tbl, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(key["id"]); got != "4" {
		t.Fatalf("next numbered id = %s, want 4: deleted row 3's id came back", got)
	}
}
