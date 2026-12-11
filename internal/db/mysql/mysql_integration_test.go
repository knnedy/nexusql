//go:build integration

package mysql_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	"github.com/knnedy/nexusql/internal/db/mysql"
)

func TestConformance(t *testing.T) {
	dbtest.Run(t, dbtest.Harness{
		Triggers: dbtest.Triggers{
			Tables: []string{`CREATE TABLE counted (id INT PRIMARY KEY, n INT, note TEXT)`,
				`CREATE TABLE count_log (id INT AUTO_INCREMENT PRIMARY KEY, what TEXT)`},
			Setup: []string{
				`CREATE TRIGGER counted_touch BEFORE UPDATE ON counted FOR EACH ROW SET NEW.note = 'touched'`,
				`CREATE TRIGGER counted_log AFTER INSERT ON counted FOR EACH ROW BEGIN
					INSERT INTO count_log (what) VALUES ('added');
					INSERT INTO count_log (what) VALUES (CONCAT('id ', NEW.id));
				END`,
			},
			Want:   map[string]string{"counted_touch": "BEFORE UPDATE", "counted_log": "AFTER INSERT"},
			Logged: 2,
		},
		RowStatements: []string{"CHECK TABLE users", "CHECKSUM TABLE users", "ANALYZE TABLE users", "OPTIMIZE TABLE users"},
		Collation: dbtest.Collation{Want: "utf8mb4_bin", Setup: []string{`CREATE TABLE sorted (id INT PRIMARY KEY,
			code VARCHAR(20) COLLATE utf8mb4_bin, plain VARCHAR(20))`},
			Table:     []string{"CREATE TABLE ledger (id INT PRIMARY KEY, note VARCHAR(20)) COLLATE utf8mb4_bin"},
			TableWant: "utf8mb4_bin"},
		Sequences: dbtest.Sequences{Draws: maria("invoice_no"), Setup: maria([]string{
			`CREATE SEQUENCE invoice_no START WITH 1000 INCREMENT BY 5 MINVALUE 10 MAXVALUE 99999 CACHE 3 CYCLE`,
			`CREATE SEQUENCE ticket_no`,
			"CREATE TABLE numbered (id INT AUTO_INCREMENT PRIMARY KEY, no INT DEFAULT nextval(`invoice_no`))",
		}), Want: maria([]db.Sequence{
			{Name: "invoice_no", Start: 1000, Increment: 5, Min: 10, Max: 99999, Cache: 3, Cycle: true},
			{Name: "ticket_no", Start: 1, Increment: 1, Min: 1, Max: math.MaxInt64 - 1, Cache: 1000},
		})},
		OnUpdate: []string{`CREATE TABLE stamped (id INT PRIMARY KEY, made TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			changed TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			precise DATETIME(3) ON UPDATE CURRENT_TIMESTAMP(3))`},
		Comments: []string{"CREATE TABLE noted (id INTEGER PRIMARY KEY, title VARCHAR(40) COMMENT 'Shown on the shelf; it''s kept short')"},
		// Databases are server-wide, so a rerun starts by dropping the last run's.
		Schemas: dbtest.Schemas{Setup: []string{
			"DROP DATABASE IF EXISTS app", "DROP DATABASE IF EXISTS bare",
			"CREATE DATABASE app", "CREATE DATABASE bare",
			"CREATE TABLE app.invoices (id int PRIMARY KEY, total decimal(8,2))",
			"INSERT INTO app.invoices VALUES (1, 9.5)",
		}},
		URI: func(t *testing.T) string { return dbtest.MySQLDB(t) },
		Connect: func(t *testing.T, uri string) db.Provider {
			p, err := mysql.Connect(context.Background(), uri)
			if err != nil {
				t.Fatalf("connect: %v", err)
			}
			t.Cleanup(p.Close)
			return p
		},
		Open: func(t *testing.T) db.Provider {
			p, err := mysql.Connect(context.Background(), dbtest.MySQLDB(t))
			if err != nil {
				t.Fatalf("connect: %v", err)
			}
			t.Cleanup(p.Close)
			return p
		},
		Schema: []string{
			`CREATE TABLE users (
				id INT AUTO_INCREMENT PRIMARY KEY,
				email VARCHAR(255) NOT NULL,
				name VARCHAR(255) NULL
			)`,
			`CREATE TABLE posts (
				id INT AUTO_INCREMENT PRIMARY KEY,
				user_id INT NOT NULL,
				title VARCHAR(255) NOT NULL,
				FOREIGN KEY (user_id) REFERENCES users(id)
			)`,
		},
		Filters: dbtest.Filters{
			Setup: []string{
				`CREATE TABLE moods (id INT AUTO_INCREMENT PRIMARY KEY, mood ENUM('happy', 'sad', 'meh') NOT NULL)`,
				`INSERT INTO moods (mood) VALUES ('happy'), ('sad'), ('happy')`,
			},
		},
		Plans: dbtest.Plans{Costs: !dbtest.MariaDB(), Measure: true},
		Values: dbtest.Values{
			Console: maria(map[string]string{"js": `"{\"a\": 1}"`}), // MariaDB JSON is text to the driver
			Setup: []string{
				`CREATE TABLE vals (id INT PRIMARY KEY, big BIGINT, small INT, amount DECIMAL(30,6),
					fl DOUBLE, ts DATETIME(1), tstz TIMESTAMP, d DATE, js JSON, bin VARBINARY(8),
					flag BOOLEAN, blank TEXT)`,
				`INSERT INTO vals VALUES (1, 9007199254740993, 42, 12345678901234567.123456, 1.5,
					'2026-01-02 03:04:05.5', '2026-01-02 00:04:05', '2026-01-02', '{"a": 1}',
					x'DEADBEEF', true, NULL)`,
			},
			// BOOLEAN is TINYINT(1): the driver reports TINYINT, so it stays 0/1.
			Want: map[string]string{
				"big": `"9007199254740993"`, "small": `42`, "amount": `"12345678901234567.123456"`,
				"fl": `1.5`, "ts": `"2026-01-02T03:04:05.5"`, "tstz": `"2026-01-02T00:04:05Z"`,
				"d": `"2026-01-02"`, "js": `{"a":1}`, "bin": `"\\xdeadbeef"`, "flag": `1`,
				"blank": `null`,
			},
		},
		Export: dbtest.Export{
			Dir: maria("testdata/mariadb"),
			// TypeORM refuses CHECKs on MySQL ("MySql does not support check constraints",
			// enforced since 8.0.16) and creates booleans as tinyint without the (1).
			// GORM trims quotes at either end of a string default, so such defaults go
			// as expressions.
			GORMLimits: func(want, _ *db.Schema) {
				if dbtest.MariaDB() {
					return // MariaDB shows such a default as the literal it is
				}
				v := `(_utf8mb4\'it\\\'s "new"\')`
				dbtest.EachField(want, func(t *db.Table, f *db.Field) {
					if t.Name == "posts" && f.Name == "title" {
						f.DefaultValue = &v
					}
				})
				for _, view := range want.Views { // MySQL shows a view column with its table's default
					for i, f := range view.Fields {
						if f.Name == "post title" {
							view.Fields[i].DefaultValue = &v
						}
					}
				}
			},
			TypeORMLimits: func(want, _ *db.Schema) {
				for i := range want.Tables {
					want.Tables[i].Checks = nil
				}
				dbtest.EachField(want, func(_ *db.Table, f *db.Field) {
					f.Range = nil // read from the CHECKs TypeORM leaves out on MySQL
					if f.NativeType == "tinyint(1)" {
						f.NativeType, f.Type = "tinyint", db.FieldTypeSmallint
					}
				})
			},
			Setup: []string{
				`CREATE TABLE users (id INT AUTO_INCREMENT PRIMARY KEY, email VARCHAR(255) NOT NULL UNIQUE COMMENT 'Where receipts go; it''s unique.\nKept lower case, \\ trimmed.', name TEXT,
					created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), joined TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					active TINYINT(1) NOT NULL DEFAULT 1, settings JSON, uid VARCHAR(36) NOT NULL DEFAULT (uuid()),
					visits INT UNSIGNED NOT NULL DEFAULT 0)`,
				`CREATE TABLE posts (id BIGINT AUTO_INCREMENT PRIMARY KEY, author_id INT NOT NULL, editor_id INT,
					title VARCHAR(200) NOT NULL DEFAULT 'it''s "new"',
					status ENUM('todo', 'in progress', 'done') NOT NULL DEFAULT 'todo',
					body BLOB, score DECIMAL(10,2) DEFAULT 1.50, ratio FLOAT, published_on DATE,
					FOREIGN KEY (author_id) REFERENCES users (id), FOREIGN KEY (editor_id) REFERENCES users (id))`,
				`CREATE INDEX posts_title_idx ON posts (title)`,
				`CREATE TRIGGER posts_trim BEFORE INSERT ON posts FOR EACH ROW BEGIN SET NEW.title = TRIM(NEW.title); SET NEW.score = COALESCE(NEW.score, 0); END`,
				`CREATE INDEX by_author ON posts (author_id, published_on)`,
				`CREATE INDEX posts_recent ON posts (published_on DESC, id)`,
				cmp.Or(maria("DO 0"), `CREATE UNIQUE INDEX posts_title_lower ON posts ((lower(title)))`), // MariaDB: no expression indexes
				`CREATE TABLE categories (id INT AUTO_INCREMENT PRIMARY KEY, parent_id INT, slug VARCHAR(40) COLLATE utf8mb4_bin NOT NULL,
					FOREIGN KEY (parent_id) REFERENCES categories (id), UNIQUE (parent_id, slug))`,
				`CREATE TABLE tags (code VARCHAR(20) PRIMARY KEY, label TEXT)`,
				`CREATE TABLE post_tags (post_id BIGINT NOT NULL, tag_code VARCHAR(20) NOT NULL, PRIMARY KEY (post_id, tag_code),
					FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE, FOREIGN KEY (tag_code) REFERENCES tags (code))`,
				`CREATE TABLE regions (country CHAR(2), code VARCHAR(10), PRIMARY KEY (country, code))`,
				`CREATE TABLE standings (season INTEGER NOT NULL, team INTEGER NOT NULL, points INTEGER, PRIMARY KEY (team, season))`,
				`CREATE TABLE offices (id INT PRIMARY KEY, country CHAR(2) NOT NULL, code VARCHAR(10) NOT NULL,
					FOREIGN KEY (country, code) REFERENCES regions (country, code) ON DELETE CASCADE ON UPDATE CASCADE)`,
				`CREATE TABLE invites (id INT AUTO_INCREMENT PRIMARY KEY, email VARCHAR(255),
					FOREIGN KEY (email) REFERENCES users (email) ON DELETE SET NULL)`,
				"CREATE TABLE `order items` (id INT AUTO_INCREMENT PRIMARY KEY, `unit price` FLOAT, qty INT NOT NULL CHECK (qty > 0), note VARCHAR(20), tag VARCHAR(20) DEFAULT 'at :noon', `line total` FLOAT GENERATED ALWAYS AS (`unit price` * qty) STORED, label VARCHAR(30) GENERATED ALWAYS AS (concat('x', qty)) VIRTUAL, CONSTRAINT note_set CHECK (note <> 'it''s'), CONSTRAINT tag_set CHECK (tag <> ':x'))",
				cmp.Or(maria("CREATE SEQUENCE order_no START WITH 1000 INCREMENT BY 5 CACHE 10"), "DO 0"), // MySQL has no sequences
				`CREATE TABLE audit_log (at DATETIME, msg TEXT) COLLATE utf8mb4_bin`,
				"CREATE VIEW b_open_posts AS SELECT id, title AS `post title`, status FROM posts WHERE status <> 'done' AND title NOT LIKE '%draft%'",
				"CREATE VIEW a_open_titles AS SELECT `post title` FROM b_open_posts",
			},
		},
		Columns: dbtest.Columns{
			Setup: []string{`CREATE TABLE d (id INT AUTO_INCREMENT PRIMARY KEY, title VARCHAR(20) DEFAULT 'it''s',
				n INT DEFAULT 5, at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, price DECIMAL(10,2) DEFAULT 1.50,
				u VARCHAR(36) DEFAULT (uuid()))`},
			Want: map[string][2]string{
				"id": {"int", "<none>"}, "title": {"varchar(20)", "'it''s'"}, "n": {"int", "5"},
				"at": {"timestamp", "CURRENT_TIMESTAMP"}, "price": {"decimal(10,2)", "1.50"}, "u": {"varchar(36)", "(uuid())"},
			},
		},
		Seed: dbtest.Seed{
			Setup: []string{
				`CREATE TABLE files (id INT AUTO_INCREMENT PRIMARY KEY, data VARBINARY(64) NOT NULL)`,
				`CREATE TABLE flags (id INT AUTO_INCREMENT PRIMARY KEY, on_off BOOLEAN NOT NULL UNIQUE)`,
				`CREATE TABLE scores (id INT AUTO_INCREMENT PRIMARY KEY, n INT NOT NULL CHECK (n BETWEEN 1 AND 50))`,
				`CREATE TABLE tasks (id INT AUTO_INCREMENT PRIMARY KEY, status ENUM('todo', 'doing', 'done') NOT NULL)`,
				`CREATE TABLE categories (id INT AUTO_INCREMENT PRIMARY KEY, parent_id INT,
					FOREIGN KEY (parent_id) REFERENCES categories (id))`,
				`CREATE TABLE teams (id INT AUTO_INCREMENT PRIMARY KEY, captain_id INT)`,
				`CREATE TABLE players (id INT AUTO_INCREMENT PRIMARY KEY, team_id INT NOT NULL,
					FOREIGN KEY (team_id) REFERENCES teams (id))`,
				`ALTER TABLE teams ADD FOREIGN KEY (captain_id) REFERENCES players (id)`,
				`CREATE TABLE memberships (player_id INT NOT NULL, team_id INT NOT NULL, PRIMARY KEY (player_id, team_id),
					FOREIGN KEY (player_id) REFERENCES players (id), FOREIGN KEY (team_id) REFERENCES teams (id))`,
				`CREATE TABLE regions (country VARCHAR(40), code VARCHAR(40), PRIMARY KEY (country, code))`,
				`CREATE TABLE offices (id INT AUTO_INCREMENT PRIMARY KEY, country VARCHAR(40) NOT NULL, code VARCHAR(40) NOT NULL,
					FOREIGN KEY (country, code) REFERENCES regions (country, code))`,
			},
		},
		Keys: dbtest.Keys{
			NoPartialIndexes: true,
			NoExprIndexes:    dbtest.MariaDB(),
			DefaultAction:    maria(db.RefAction("RESTRICT")), // InnoDB treats the two alike
			Setup: []string{
				`CREATE TABLE parent (a INTEGER, b INTEGER, PRIMARY KEY (a, b))`,
				`CREATE TABLE child (id INTEGER PRIMARY KEY, pa INTEGER, pb INTEGER,
					FOREIGN KEY (pa, pb) REFERENCES parent (a, b))`,
				`CREATE TABLE auto_key (id INT AUTO_INCREMENT PRIMARY KEY, v TEXT)`,
			},
			Auto: map[string]bool{"auto_key.id": true, "child.id": false, "parent.a": false},
		},
	})
}

func TestStatementsThatMayReturnRows(t *testing.T) {
	p, err := mysql.Connect(context.Background(), dbtest.MySQLDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	for _, c := range []struct {
		name, sql, column, first string
		rows                     int
	}{
		{"CALL returns the procedure's result set", `CREATE TABLE nums (n INT);
			INSERT INTO nums VALUES (3), (1), (2);
			CREATE PROCEDURE sorted() SELECT n FROM nums ORDER BY n; CALL sorted()`, "n", "1", 3},
		{"EXECUTE runs a prepared SELECT", "PREPARE q FROM 'SELECT 7 AS seven'; EXECUTE q", "seven", "7", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, err := dbtest.Script(context.Background(), p, c.sql, 0)
			if err != nil {
				t.Fatal(err)
			}
			if !res.IsWrite || len(res.Columns) != 1 || res.Columns[0] != c.column || len(res.Rows) != c.rows ||
				dbtestStr(res.Rows[0][0]) != c.first {
				t.Fatalf("got %+v, want %d %s rows starting %s, as a write", res, c.rows, c.column, c.first)
			}
		})
	}
}

func TestCallShowsEveryResultSet(t *testing.T) {
	ctx := context.Background()
	p, err := mysql.Connect(ctx, dbtest.MySQLDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	if _, err := dbtest.Script(ctx, p, `CREATE TABLE nums (n INT); INSERT INTO nums VALUES (3), (1), (2);
		CREATE PROCEDURE report() BEGIN
			SELECT count(*) AS total FROM nums;
			SELECT n FROM nums ORDER BY n;
			SELECT 'x' AS a, 'y' AS b;
		END`, 0); err != nil {
		t.Fatal(err)
	}

	t.Run("in order, after the first", func(t *testing.T) {
		res, err := dbtest.Script(ctx, p, "CALL report()", 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Columns) != 1 || res.Columns[0] != "total" || dbtestStr(res.Rows[0][0]) != "3" {
			t.Fatalf("first set %v %v, want total 3", res.Columns, res.Rows)
		}
		if len(res.More) != 2 {
			t.Fatalf("got %d more sets, want 2 (the status packet is not a set)", len(res.More))
		}
		if m := res.More[0]; len(m.Columns) != 1 || m.Columns[0] != "n" || len(m.Rows) != 3 || dbtestStr(m.Rows[0][0]) != "1" || m.Truncated {
			t.Fatalf("second set %+v, want n 1,2,3", m)
		}
		if m := res.More[1]; len(m.Columns) != 2 || m.Columns[1] != "b" || len(m.ColumnTypes) != 2 || dbtestStr(m.Rows[0][1]) != "y" {
			t.Fatalf("third set %+v, want a, b = x, y", m)
		}
	})

	t.Run("a later set that fails fails the run", func(t *testing.T) {
		_, err := dbtest.Script(ctx, p, "CREATE PROCEDURE broken() BEGIN SELECT 1 AS a; SELECT * FROM missing; END; CALL broken()", 0)
		if err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatalf("err = %v, want the missing table reported", err)
		}
	})

	t.Run("caps each set and reads none after a cut one", func(t *testing.T) {
		res, err := dbtest.Script(ctx, p, "CALL report()", 2)
		if err != nil {
			t.Fatal(err)
		}
		if res.Truncated || len(res.More) != 1 || len(res.More[0].Rows) != 2 || !res.More[0].Truncated {
			t.Fatalf("got first truncated=%v, more %+v; want the second set cut at 2 rows and no third", res.Truncated, res.More)
		}
		if _, err := dbtest.Script(ctx, p, "SELECT 1", 0); err != nil {
			t.Fatalf("the pool is unusable after a cut set: %v", err)
		}
	})
}

// Another database's table is sized from its own statistics, not a same-named table's here.
func TestRowCountsReadTheTablesOwnDatabase(t *testing.T) {
	ctx := context.Background()
	p, err := mysql.Connect(ctx, dbtest.MySQLDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	other := fmt.Sprintf("ledger_%d", time.Now().UnixNano())
	if _, err := dbtest.Script(ctx, p, fmt.Sprintf(`CREATE TABLE d (n int); INSERT INTO d VALUES (0), (1), (2), (3), (4), (5), (6), (7), (8), (9);
		CREATE TABLE invoices (id int PRIMARY KEY);
		INSERT INTO invoices SELECT a.n + 10*b.n + 100*c.n + 1000*e.n + 10000*f.n + 1 FROM d a, d b, d c, d e, d f WHERE f.n < 2;
		ANALYZE TABLE invoices;
		CREATE DATABASE %[1]s; CREATE TABLE %[1]s.invoices (id int PRIMARY KEY); INSERT INTO %[1]s.invoices VALUES (1)`, other), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = dbtest.Script(context.Background(), p, "DROP DATABASE "+other, 0) })
	sch, err := p.IntrospectSchema(ctx, other)
	if err != nil {
		t.Fatal(err)
	}
	counts, err := p.RowCounts(ctx, sch.Tables)
	if err != nil || counts["invoices"] != (db.RowCount{Rows: 1, Kind: db.CountExact}) {
		t.Fatalf("counts = %+v (err %v), want exactly 1", counts, err)
	}
}

func dbtestStr(v any) string {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return fmt.Sprint(v)
}

func TestKeysIntoOtherDatabasesAreKeptAside(t *testing.T) {
	ctx := context.Background()
	p, err := mysql.Connect(ctx, dbtest.MySQLDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	other := fmt.Sprintf("billing_%d", time.Now().UnixNano())
	// other.users shares its name with users here; a line to it would land on the wrong table.
	if _, err := dbtest.Script(ctx, p, fmt.Sprintf(`CREATE DATABASE %[1]s;
		CREATE TABLE %[1]s.users (id int PRIMARY KEY);
		CREATE TABLE users (id int PRIMARY KEY);
		CREATE TABLE orders (id int PRIMARY KEY,
			buyer int, FOREIGN KEY (buyer) REFERENCES %[1]s.users (id),
			owner int, FOREIGN KEY (owner) REFERENCES users (id))`, other), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = dbtest.Script(context.Background(), p, "DROP DATABASE "+other, 0) })
	sch, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range sch.Relations {
		got = append(got, r.SourceTable+"."+r.SourceField+"->"+r.TargetTable)
	}
	if fmt.Sprint(got) != "[orders.owner->users]" {
		t.Fatalf("relations = %v, want only the key into this database", got)
	}
	if len(sch.Outside) != 1 || sch.Outside[0].SourceField != "buyer" || sch.Outside[0].TargetSchema != other ||
		sch.Outside[0].TargetTable != "users" || sch.Outside[0].TargetField != "id" {
		t.Fatalf("outside = %+v, want orders.buyer -> %s.users.id", sch.Outside, other)
	}
	tbl, _ := sch.Table("orders")
	if f, _ := tbl.Field("buyer"); !f.IsForeignKey {
		t.Error("buyer lost its foreign key flag")
	}
}

func TestLargeTablesUseTheDatabaseEstimate(t *testing.T) {
	ctx := context.Background()
	p, err := mysql.Connect(context.Background(), dbtest.MySQLDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	sql := "CREATE TABLE heap (n int); INSERT INTO heap VALUES (1);" + strings.Repeat("INSERT INTO heap SELECT n FROM heap;", 15) + "ANALYZE TABLE heap"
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
	good, err := url.Parse(dbtest.MySQLDB(t))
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
		_, err := mysql.Connect(context.Background(), c.uri)
		var ce *db.ConnectError
		if !errors.As(err, &ce) || ce.Reason != c.want {
			t.Errorf("%s: %v, want reason %q", c.want, err, c.want)
		}
	}
}

// maria is v on MariaDB, which reports some things differently, and zero on MySQL.
func maria[T any](v T) T {
	var zero T
	if dbtest.MariaDB() {
		return v
	}
	return zero
}
