package api_test

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/api"
	"github.com/knnedy/nexusql/internal/db/dbtest"
	_ "github.com/knnedy/nexusql/internal/db/mysql"
	_ "github.com/knnedy/nexusql/internal/db/postgres"
	_ "github.com/knnedy/nexusql/internal/db/sqlite"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/session"
	"github.com/knnedy/nexusql/internal/studio"
)

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	sess := session.NewStore()
	t.Cleanup(sess.Clear)
	return api.Router(studio.New(sess, proj, studio.Config{}), api.Config{})
}

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestProjectListNeverContainsThePassword(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "POST", "/projects", `{"name":"shop","uri":"postgres://app:s3cret-pw@db.local/shop"}`); w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	w := call(h, "GET", "/projects", "")
	if strings.Contains(w.Body.String(), "s3cret-pw") {
		t.Fatalf("GET /projects leaks the password: %s", w.Body)
	}
	if !strings.Contains(w.Body.String(), `"displayUri":"postgres://app:****@db.local/shop"`) {
		t.Fatalf("missing redacted displayUri: %s", w.Body)
	}
}

func TestConnectByProjectID(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	w := call(h, "POST", "/projects", `{"name":"local","uri":"`+uri+`"}`)
	var created struct {
		Project struct{ ID string } `json:"project"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.Project.ID == "" {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	w = call(h, "POST", "/connect", `{"projectId":"`+created.Project.ID+`"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"projectId":"`+created.Project.ID+`"`) {
		t.Fatalf("connect by id: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/connect", `{"projectId":"missing"}`); w.Code != http.StatusNotFound {
		t.Fatalf("unknown id: %d, want 404", w.Code)
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	h := newAPI(t)
	big := `{"sql":"SELECT '` + strings.Repeat("x", 2<<20) + `'"}`
	if w := call(h, "POST", "/query", big); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d, want 413", w.Code)
	}
}

func TestUpdateRowBody(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	for _, q := range []string{
		`{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)","confirmed":true}`,
		`{"sql":"INSERT INTO t VALUES (1, 'a')","confirmed":true}`,
	} {
		if w := call(h, "POST", "/query", q); w.Code != http.StatusOK {
			t.Fatalf("query: %d %s", w.Code, w.Body)
		}
	}

	// In order: the null update must be the last successful one.
	for _, c := range []struct {
		body string
		want int
	}{
		{`{"key":{"id":"1"},"column":"v","value":"b"}`, http.StatusOK},
		{`{"key":{"id":"1"},"column":"v","value":null}`, http.StatusOK},
		{`{"key":{"id":"1"},"column":"v"}`, http.StatusBadRequest}, // value omitted
		{`{"key":{"id":"1"},"column":"v","value":5}`, http.StatusBadRequest},
		{`{"key":{"id":"9"},"column":"v","value":"b"}`, http.StatusNotFound},
	} {
		if w := call(h, "PATCH", "/rows/t", c.body); w.Code != c.want {
			t.Errorf("%s: %d %s, want %d", c.body, w.Code, w.Body, c.want)
		}
	}
	w := call(h, "GET", "/rows/t?filters="+url.QueryEscape(`[{"column":"id","op":"eq","values":["1"]}]`), "")
	if !strings.Contains(w.Body.String(), `"v":null`) {
		t.Fatalf("value after null update: %s", w.Body)
	}
}

func TestInsertAndDeleteRows(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/query", `{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT NOT NULL, note TEXT)","confirmed":true}`); w.Code != http.StatusOK {
		t.Fatalf("query: %d %s", w.Code, w.Body)
	}

	for _, c := range []struct {
		body string
		want int
		out  string
	}{
		{`{"values":{"v":"a","note":null}}`, http.StatusCreated, `{"key":{"id":1}}`},
		{`{"values":{"v":"b"}}`, http.StatusCreated, `{"key":{"id":2}}`},
		{`{"values":{"v":5}}`, http.StatusBadRequest, ""},
		{`{"values":{"ghost":"x"}}`, http.StatusBadRequest, ""},
		{`{"values":{"note":"no v"}}`, http.StatusBadRequest, ""},
	} {
		w := call(h, "POST", "/rows/t", c.body)
		if w.Code != c.want || (c.out != "" && strings.TrimSpace(w.Body.String()) != c.out) {
			t.Errorf("insert %s: %d %s, want %d %s", c.body, w.Code, w.Body, c.want, c.out)
		}
	}

	for _, c := range []struct {
		body string
		want int
		out  string
	}{
		{`{"keys":[{"id":"1"},{"id":"9"}]}`, http.StatusNotFound, ""},
		{`{"keys":[{"v":"a"}]}`, http.StatusBadRequest, ""},
		{`{"keys":[]}`, http.StatusBadRequest, ""},
		{`{"keys":[{"id":"1"},{"id":"2"}]}`, http.StatusOK, `{"deleted":2}`},
	} {
		w := call(h, "POST", "/rows/t/delete", c.body)
		if w.Code != c.want || (c.out != "" && strings.TrimSpace(w.Body.String()) != c.out) {
			t.Errorf("delete %s: %d %s, want %d %s", c.body, w.Code, w.Body, c.want, c.out)
		}
	}
	if w := call(h, "GET", "/rows/t/count", ""); !strings.Contains(w.Body.String(), `"total":0`) {
		t.Fatalf("rows left: %s, want none", w.Body)
	}
}

func TestRowsFilterParam(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	q := `{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT); INSERT INTO t (v) VALUES ('a'), ('b')","confirmed":true}`
	if w := call(h, "POST", "/query", q); w.Code != http.StatusOK {
		t.Fatalf("query: %d %s", w.Code, w.Body)
	}
	for _, c := range []struct {
		filters string
		want    int
		total   int64
	}{
		{`[{"column":"v","op":"eq","values":["b"]}]`, http.StatusOK, 1},
		{`[]`, http.StatusOK, 2},
		{`[{"column":"v","op":"eq","values":["b"]}`, http.StatusBadRequest, 0}, // not JSON
		{`[{"column":"nope","op":"eq","values":["b"]}]`, http.StatusBadRequest, 0},
		{`[{"column":"v","op":"lt","values":["b"]}]`, http.StatusBadRequest, 0},
	} {
		w := call(h, "GET", "/rows/t/count?filters="+url.QueryEscape(c.filters), "")
		var res struct{ Total int64 }
		_ = json.Unmarshal(w.Body.Bytes(), &res)
		if w.Code != c.want || (c.want == http.StatusOK && res.Total != c.total) {
			t.Errorf("%s: %d %s, want %d with total %d", c.filters, w.Code, w.Body, c.want, c.total)
		}
	}
}

func TestRowsPagingParams(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	q := `{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT); INSERT INTO t (v) VALUES ('a'), ('b'), ('c')","confirmed":true}`
	if w := call(h, "POST", "/query", q); w.Code != http.StatusOK {
		t.Fatalf("query: %d %s", w.Code, w.Body)
	}
	type page struct {
		Rows    []map[string]any
		HasMore bool
		Cursor  []string
	}
	get := func(path string) (int, page) {
		w := call(h, "GET", path, "")
		var p page
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		return w.Code, p
	}

	code, p := get("/rows/t?pageSize=2")
	if code != http.StatusOK || len(p.Rows) != 2 || !p.HasMore || !slices.Equal(p.Cursor, []string{"2"}) {
		t.Fatalf("first page: %d %+v", code, p)
	}
	code, p = get("/rows/t?pageSize=2&after=" + url.QueryEscape(`["2"]`))
	if code != http.StatusOK || len(p.Rows) != 1 || p.HasMore || p.Cursor != nil {
		t.Fatalf("after cursor: %d %+v", code, p)
	}
	if code, _ := get("/rows/t?after=" + url.QueryEscape(`["2"`)); code != http.StatusBadRequest {
		t.Errorf("malformed cursor: %d, want 400", code)
	}
	if code, _ := get("/rows/t?after=" + url.QueryEscape(`["x"]`)); code != http.StatusBadRequest {
		t.Errorf("non-integer cursor: %d, want 400", code)
	}
	w := call(h, "GET", "/rows/t/count?search=b", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"total":1}` {
		t.Errorf("count: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/rows/ghost/count", ""); w.Code != http.StatusBadRequest {
		t.Errorf("count of unknown table: %d, want 400", w.Code)
	}
}

func TestQueryResultsAlwaysCarryArrays(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "q.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"q"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	for _, sql := range []string{"CREATE TABLE t (x INT)", "SELECT x FROM t", "BEGIN; COMMIT"} {
		w := call(h, "POST", "/query", `{"sql":"`+sql+`","confirmed":true}`)
		var res struct {
			Columns     []string `json:"columns"`
			ColumnTypes []string `json:"columnTypes"`
			Rows        [][]any  `json:"rows"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res.Columns == nil || res.ColumnTypes == nil || res.Rows == nil {
			t.Errorf("%q: %d %s: columns, their types and rows must be arrays, never null", sql, w.Code, w.Body)
		}
		if sql == "SELECT x FROM t" && (len(res.ColumnTypes) != 1 || res.ColumnTypes[0] != "int") {
			t.Errorf("column types %q, want [int]", res.ColumnTypes)
		}
	}
}

func TestReadOnlySwitch(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "GET", "/connection/read-only", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("without a connection: %d %s, want 401", w.Code, w.Body)
	}
	uri := dbtest.SQLiteFile(t, "ro.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"ro"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT); INSERT INTO t VALUES (1, 'a')","confirmed":true}`)

	for _, c := range []struct{ method, body, want string }{
		{"GET", "", `{"readOnly":false}`},
		{"PUT", `{"readOnly":true}`, `{"readOnly":true}`},
		{"GET", "", `{"readOnly":true}`},
	} {
		w := call(h, c.method, "/connection/read-only", c.body)
		if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != c.want {
			t.Fatalf("%s %s: %d %s, want %s", c.method, c.body, w.Code, w.Body, c.want)
		}
	}
	if w := call(h, "PUT", "/connection/read-only", `{}`); w.Code != http.StatusBadRequest {
		t.Errorf("missing readOnly: %d, want 400", w.Code)
	}
	if w := call(h, "PATCH", "/rows/t", `{"key":{"id":"1"},"column":"v","value":"b"}`); w.Code != http.StatusConflict {
		t.Errorf("edit while read-only: %d %s, want 409", w.Code, w.Body)
	}
}

func TestSeedReportsSkippedRows(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "seed.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"seed"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE flags (id INTEGER PRIMARY KEY, on_off BOOLEAN NOT NULL UNIQUE)","confirmed":true}`)

	w := call(h, "POST", "/seed", `{"rowsPerTable":4}`)
	var res struct {
		RowsInserted map[string]int    `json:"rowsInserted"`
		Skipped      map[string]int    `json:"skipped"`
		Problems     map[string]string `json:"problems"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || w.Code != http.StatusOK {
		t.Fatalf("seed: %d %s", w.Code, w.Body)
	}
	if res.RowsInserted["flags"] != 2 || res.Skipped["flags"] != 2 || !strings.Contains(res.Problems["flags"], "UNIQUE") {
		t.Fatalf("seed = %s, want 2 inserted, 2 skipped and the reason", w.Body)
	}
}

func TestSeedChosenTablesAndSamples(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "sample.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"s"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE owners (id INTEGER PRIMARY KEY, name TEXT NOT NULL); CREATE TABLE pets (id INTEGER PRIMARY KEY AUTOINCREMENT, owner_id INTEGER NOT NULL REFERENCES owners (id), name TEXT NOT NULL, kind TEXT NOT NULL CHECK (kind IN ('cat', 'dog')))","confirmed":true}`)

	w := call(h, "GET", "/seed/plan", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"order":["owners","pets"]}` {
		t.Fatalf("plan: %d %s, want owners before pets", w.Code, w.Body)
	}

	w = call(h, "POST", "/seed/sample", `{"table":"pets","rows":3}`)
	var sample struct {
		Rows []map[string]*string `json:"rows"`
		Refs map[string]string    `json:"refs"`
		Auto []string             `json:"auto"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &sample); err != nil || w.Code != http.StatusOK {
		t.Fatalf("sample: %d %s", w.Code, w.Body)
	}
	if len(sample.Rows) != 3 || sample.Refs["owner_id"] != "owners" || strings.Join(sample.Auto, ",") != "id" {
		t.Fatalf("sample = %s, want 3 rows, owner_id -> owners, id automatic", w.Body)
	}
	for _, r := range sample.Rows {
		if r["name"] == nil || *r["name"] == "" || r["kind"] == nil || (*r["kind"] != "cat" && *r["kind"] != "dog") {
			t.Errorf("sample row %v: want a name and an allowed kind", r)
		}
		if _, ok := r["owner_id"]; ok {
			t.Errorf("sample row %v: the key is only known once a parent row is picked", r)
		}
	}
	if w := call(h, "POST", "/seed/sample", `{"table":"nope"}`); w.Code != http.StatusBadRequest {
		t.Errorf("unknown table: %d %s, want 400", w.Code, w.Body)
	}

	w = call(h, "POST", "/seed", `{"nullChance":0,"tables":{"owners":2,"pets":5}}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"pets":5`) || !strings.Contains(w.Body.String(), `"owners":2`) {
		t.Fatalf("seed chosen tables: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/seed", `{"tables":{"nope":1}}`); w.Code != http.StatusBadRequest {
		t.Errorf("unknown table: %d %s, want 400", w.Code, w.Body)
	}
}

func TestExportFormatsAreListedAndRendered(t *testing.T) {
	h := newAPI(t)
	w := call(h, "GET", "/export", "")
	var list struct {
		Formats []struct{ ID, Label, Language, Filename string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || w.Code != http.StatusOK {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	var ids []string
	for _, f := range list.Formats {
		if f.Label == "" || f.Language == "" || f.Filename == "" {
			t.Errorf("format %q is missing display fields: %+v", f.ID, f)
		}
		ids = append(ids, f.ID)
	}
	if strings.Join(ids, ",") != "sql,prisma,drizzle,kysely,sqlalchemy,gorm,typeorm,dbml,mermaid" {
		t.Fatalf("formats = %v, want sql,prisma,drizzle,kysely,sqlalchemy,gorm,typeorm,dbml,mermaid in order", ids)
	}

	// Unknown formats are not found, connected or not.
	if w := call(h, "GET", "/export/nope", ""); w.Code != http.StatusNotFound {
		t.Fatalf("unknown format before connecting: %d %s", w.Code, w.Body)
	}
	uri := dbtest.SQLiteFile(t, "x.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/query", `{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY)","confirmed":true}`); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/export/nope", ""); w.Code != http.StatusNotFound {
		t.Fatalf("unknown format: %d %s", w.Code, w.Body)
	}
	w = call(h, "GET", "/export/drizzle", "")
	var out struct{ Format, Schema string }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK {
		t.Fatalf("drizzle: %d %s", w.Code, w.Body)
	}
	if out.Format != "drizzle" || !strings.Contains(out.Schema, "sqliteTable('t'") {
		t.Fatalf("drizzle export = %+v", out)
	}
}

func TestExportOfChosenTables(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "some.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE owners (id INTEGER PRIMARY KEY); CREATE TABLE vets (id INTEGER PRIMARY KEY); CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id), vet_id INTEGER REFERENCES vets (id))","confirmed":true}`)

	w := call(h, "GET", "/export/sql?tables=pets&tables=owners", "")
	var out struct{ Schema string }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK {
		t.Fatalf("export: %d %s", w.Code, w.Body)
	}
	if !strings.Contains(out.Schema, `CREATE TABLE "pets"`) || !strings.Contains(out.Schema, `CREATE TABLE "owners"`) {
		t.Errorf("chosen tables missing:\n%s", out.Schema)
	}
	if strings.Contains(out.Schema, `"vets"`) {
		t.Errorf("vets was not chosen, and pets' key to it should be a plain column:\n%s", out.Schema)
	}
	if w := call(h, "GET", "/export/sql?tables=pets&tables=nope", ""); w.Code != http.StatusBadRequest {
		t.Errorf("unknown table: %d %s, want 400", w.Code, w.Body)
	}
}

func TestTableDDL(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "ddl.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE owners (id INTEGER PRIMARY KEY); CREATE TABLE pets (id INTEGER PRIMARY KEY AUTOINCREMENT, owner_id INTEGER REFERENCES owners (id) ON DELETE CASCADE, name TEXT NOT NULL); CREATE INDEX pets_name ON pets (name)","confirmed":true}`)

	w := call(h, "GET", "/tables/pets/ddl", "")
	var res struct{ DDL string }
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || w.Code != http.StatusOK {
		t.Fatalf("ddl: %d %s", w.Code, w.Body)
	}
	for _, part := range []string{
		`CREATE TABLE "pets"`, `"id" INTEGER PRIMARY KEY AUTOINCREMENT`, `"name" TEXT NOT NULL`,
		`REFERENCES "owners" ("id") ON DELETE CASCADE`, `CREATE INDEX "pets_name" ON "pets" ("name")`,
	} {
		if !strings.Contains(res.DDL, part) {
			t.Errorf("ddl lacks %q:\n%s", part, res.DDL)
		}
	}
	if strings.Contains(res.DDL, `CREATE TABLE "owners"`) {
		t.Errorf("ddl has another table:\n%s", res.DDL)
	}
	if w := call(h, "GET", "/tables/nope/ddl", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown table: %d %s", w.Code, w.Body)
	}
}

func TestConnectCreatesOnlyWhenAsked(t *testing.T) {
	h := newAPI(t)
	path := filepath.Join(t.TempDir(), "new.db")
	body := `{"name":"new","uri":"sqlite://` + path + `"`
	if w := call(h, "POST", "/connect", body+`}`); w.Code != http.StatusBadRequest {
		t.Fatalf("missing file without create: %d %s, want 400", w.Code, w.Body)
	}
	if w := call(h, "POST", "/connect", body+`,"create":true}`); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}

func TestQueryKeepsColumnsThatShareAName(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "dup.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"dup"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	w := call(h, "POST", "/query", `{"sql":"SELECT 1 AS id, 2 AS id"}`)
	if !strings.Contains(w.Body.String(), `"rows":[[1,2]]`) {
		t.Errorf("%d %s: want each column's own value", w.Code, w.Body)
	}
}

func TestSchemaRowCounts(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "GET", "/schema/row-counts", ""); w.Code == http.StatusOK {
		t.Errorf("without a connection: %d, want an error", w.Code)
	}
	uri := dbtest.SQLiteFile(t, "counts.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"counts"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE t (x INT); INSERT INTO t VALUES (1), (2)","confirmed":true}`)
	w := call(h, "GET", "/schema/row-counts", "")
	if want := `{"counts":{"t":{"rows":2,"kind":"exact"}}}`; strings.TrimSpace(w.Body.String()) != want {
		t.Errorf("%d %s, want %s", w.Code, w.Body, want)
	}
}

func TestConnectSaysWhyItFailed(t *testing.T) {
	h := newAPI(t)
	for _, uri := range []string{"postgres://u@127.0.0.1:1/x?sslmode=disable", "mysql://u@127.0.0.1:1/x"} {
		w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`)
		var res struct{ Error, Reason string }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || w.Code != http.StatusBadRequest || res.Reason != "refused" || res.Error == "" {
			t.Errorf("%s: %d %s, want 400 with reason refused and the driver's message", uri, w.Code, w.Body)
		}
	}
}

func TestProjectListSaysWherePasswordsAreKept(t *testing.T) {
	w := call(newAPI(t), "GET", "/projects", "") // no keychain in tests
	if !strings.Contains(w.Body.String(), `"passwords":"file"`) {
		t.Fatalf("GET /projects: %s", w.Body)
	}
}

func TestSchemaListsViews(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "views.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"views"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE t (x INT); CREATE VIEW v AS SELECT x FROM t","confirmed":true}`)
	var res struct {
		Tables []struct{ Name string }
		Views  []struct{ Name, Definition string }
	}
	w := call(h, "GET", "/schema", "")
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || len(res.Tables) != 1 || len(res.Views) != 1 || res.Views[0].Name != "v" || res.Views[0].Definition != "SELECT x FROM t" {
		t.Fatalf("GET /schema: %d %s", w.Code, w.Body)
	}
}

// One schema per connection (SQLite): an empty list, so no switcher, and no schema to choose.
func TestSchemaList(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "GET", "/schemas", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("without a connection: %d %s, want 401", w.Code, w.Body)
	}
	uri := dbtest.SQLiteFile(t, "one.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"one"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schemas", ""); w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"schemas":[],"active":""}` {
		t.Fatalf("GET /schemas: %d %s", w.Code, w.Body)
	}
	for _, body := range []string{`{"name":"main"}`, `{}`, `{"name":""}`} {
		if w := call(h, "PUT", "/schemas/active", body); w.Code != http.StatusBadRequest {
			t.Errorf("PUT %s: %d %s, want 400", body, w.Code, w.Body)
		}
	}
}

// importForm is the multipart body the import endpoint takes: options, then the file.
func importForm(t *testing.T, options, csv string) (string, string) {
	t.Helper()
	var b strings.Builder
	mw := multipart.NewWriter(&b)
	if err := mw.WriteField("options", options); err != nil {
		t.Fatal(err)
	}
	fw, err := mw.CreateFormFile("file", "rows.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(fw, csv); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String(), mw.FormDataContentType()
}

func TestImportCSV(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/query", `{"sql":"CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT NOT NULL)","confirmed":true}`); w.Code != http.StatusOK {
		t.Fatalf("query: %d %s", w.Code, w.Body)
	}
	send := func(path, contentType, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := send("/rows/t/import/preview", "text/csv", "V;id\na;1\nb;2\n")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"delimiter":";"`) || !strings.Contains(w.Body.String(), `"columns":["v","id"]`) || !strings.Contains(w.Body.String(), `"rows":2`) {
		t.Fatalf("preview: %d %s", w.Code, w.Body)
	}
	if w := send("/rows/t/import/preview", "text/csv", "v\n"+strings.Repeat("a", 64<<20)); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("a file over 64 MiB: %d, want 413", w.Code)
	}
	if w := send("/rows/t/import/preview?delimiter=,", "text/csv", "V;id\na;1\n"); !strings.Contains(w.Body.String(), `"headers":["V;id"]`) {
		t.Fatalf("preview with a delimiter: %d %s", w.Code, w.Body)
	}
	if w := send("/rows/t/import/preview", "text/csv", "a,b\n1,2,3\n"); w.Code != http.StatusBadRequest {
		t.Fatalf("malformed preview: %d %s, want 400", w.Code, w.Body)
	}

	body, ct := importForm(t, `{"delimiter":";","columns":["v",""]}`, "V;id\na;1\nb;2\n")
	if w := send("/rows/t/import", ct, body); w.Code != http.StatusCreated || strings.TrimSpace(w.Body.String()) != `{"imported":2}` {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	body, ct = importForm(t, `{"columns":["v"]}`, "v\n"+strings.Repeat("a", 64<<20))
	if w := send("/rows/t/import", ct, body); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("an import over 64 MiB: %d, want 413", w.Code)
	}
	body, ct = importForm(t, `{"columns":["ghost"]}`, "v\na\n")
	if w := send("/rows/t/import", ct, body); w.Code != http.StatusBadRequest {
		t.Fatalf("unknown column: %d %s, want 400", w.Code, w.Body)
	}
	if w := send("/rows/t/import", "text/csv", "v\na\n"); w.Code != http.StatusBadRequest {
		t.Fatalf("not a form: %d %s, want 400", w.Code, w.Body)
	}
	if w := call(h, "GET", "/rows/t/count", ""); !strings.Contains(w.Body.String(), `"total":2`) {
		t.Fatalf("rows: %s, want 2", w.Body)
	}
}

func TestSavedQueries(t *testing.T) {
	h := newAPI(t)
	w := call(h, "POST", "/projects", `{"name":"shop","uri":"sqlite:///tmp/shop.db"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create project: %d %s", w.Code, w.Body)
	}
	var created struct{ Project struct{ ID string } }
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	base := "/projects/" + created.Project.ID + "/queries"

	w = call(h, "POST", base, `{"name":"orders","sql":"SELECT 1"}`)
	var q struct{ ID, Name, SQL string }
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &q) != nil || q.ID == "" || q.Name != "orders" {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	for _, c := range []struct {
		method, path, body string
		want               int
	}{
		{"POST", base, `{"name":"Orders","sql":"SELECT 2"}`, http.StatusConflict},
		{"POST", base, `{"name":"","sql":"SELECT 2"}`, http.StatusBadRequest},
		{"POST", "/projects/ghost/queries", `{"name":"a","sql":"SELECT 2"}`, http.StatusNotFound},
		{"PUT", base + "/" + q.ID, `{"name":"all orders","sql":"SELECT 3"}`, http.StatusOK},
		{"PUT", base + "/nope", `{"name":"x","sql":"SELECT 3"}`, http.StatusNotFound},
	} {
		if w := call(h, c.method, c.path, c.body); w.Code != c.want {
			t.Errorf("%s %s %s: %d %s, want %d", c.method, c.path, c.body, w.Code, w.Body, c.want)
		}
	}
	if w := call(h, "GET", base, ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"name":"all orders"`) || !strings.Contains(w.Body.String(), `"sql":"SELECT 3"`) {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	if w := call(h, "DELETE", base+"/"+q.ID, ""); w.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", base, ""); strings.TrimSpace(w.Body.String()) != `{"queries":[]}` {
		t.Fatalf("after delete: %s", w.Body)
	}
}

func TestSchemaEditing(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"x"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schema/editing", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `{"kind":"auto_number","type":"INTEGER"}`) || !strings.Contains(w.Body.String(), `"requiredNeedsDefault":true`) {
		t.Fatalf("editing: %d %s", w.Code, w.Body)
	}
	table := `{"name":"books","columns":[{"name":"id","kind":"auto_number","key":"primary"},{"name":"title","kind":"text","required":true}]}`
	w := call(h, "POST", "/schema/tables/preview", table)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"sql":"CREATE TABLE \"books\"`) {
		t.Fatalf("preview: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schema", ""); strings.Contains(w.Body.String(), `"books"`) {
		t.Fatalf("a preview created the table: %s", w.Body)
	}
	if w := call(h, "POST", "/schema/tables", table); w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/schema/tables", table); w.Code != http.StatusConflict {
		t.Fatalf("create again: %d %s, want 409", w.Code, w.Body)
	}
	changes := `{"adds":[{"name":"author_id","references":{"table":"books","column":"id","onDelete":"SET NULL"}}],"renames":[{"from":"title","to":"name"}]}`
	if w := call(h, "POST", "/schema/tables/books/changes/preview", changes); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"sql":"BEGIN;\nALTER TABLE \"books\" RENAME COLUMN \"title\" TO \"name\";\nALTER TABLE \"books\" ADD COLUMN \"author_id\" INTEGER REFERENCES`) {
		t.Fatalf("changes preview: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/schema/tables/books/changes", changes); w.Code != http.StatusCreated {
		t.Fatalf("changes: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schema", ""); !strings.Contains(w.Body.String(), `"author_id"`) || strings.Contains(w.Body.String(), `"title"`) {
		t.Fatalf("schema after changes: %s", w.Body)
	}
	if w := call(h, "POST", "/schema/tables/books/changes", `{"adds":[{"name":"x","kind":"text","key":"unique"}]}`); w.Code != http.StatusBadRequest {
		t.Fatalf("unique on SQLite: %d %s, want 400", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schema/tables/books/editing", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"author_id":"This database can't delete a column that references another table."`) || !strings.Contains(w.Body.String(), `"pointedToBy":[]`) {
		t.Fatalf("table editing: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/schema/tables/books/drop/preview", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"sql":"DROP TABLE \"books\";"`) {
		t.Fatalf("drop preview: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/schema/tables/books/drop", ""); w.Code != http.StatusOK {
		t.Fatalf("drop: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schema", ""); strings.Contains(w.Body.String(), `"books"`) {
		t.Fatalf("books still there: %s", w.Body)
	}
}

func TestCompare(t *testing.T) {
	h := newAPI(t)
	connectTo := func(name string, sql ...string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name+".db")
		w := call(h, "POST", "/connect", `{"uri":"sqlite://`+path+`","name":"`+name+`","create":true}`)
		var res struct{ ProjectID string }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res.ProjectID == "" {
			t.Fatalf("connect %s: %d %s", name, w.Code, w.Body)
		}
		for _, q := range sql {
			if w := call(h, "POST", "/query", `{"sql":"`+q+`","confirmed":true}`); w.Code != http.StatusOK {
				t.Fatalf("%s: %d %s", q, w.Code, w.Body)
			}
		}
		return res.ProjectID
	}
	other := connectTo("other", "CREATE TABLE loans (id INTEGER PRIMARY KEY)")
	connectTo("here")

	w := call(h, "GET", "/projects/"+other+"/compare", "")
	if w.Code != http.StatusOK {
		t.Fatalf("compare: %d %s", w.Code, w.Body)
	}
	var got struct {
		There   struct{ Name, Provider string }
		Schema  string
		Schemas []any
		Diff    struct{ Tables, Views, Enums []struct{ Name, Side string } }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.There.Name != "other" || got.Schemas == nil || got.Diff.Views == nil || got.Diff.Enums == nil ||
		len(got.Diff.Tables) != 1 || got.Diff.Tables[0] != (struct{ Name, Side string }{"loans", "there"}) {
		t.Fatalf("compare = %s", w.Body)
	}
	if w := call(h, "GET", "/projects/"+other+"/compare?schema=nope", ""); w.Code != http.StatusBadRequest {
		t.Errorf("unknown schema: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/projects/ghost/compare", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown project: %d %s", w.Code, w.Body)
	}

	w = call(h, "GET", "/projects/"+other+"/migration", "")
	var mig struct{ Up, Down struct{ SQL string } }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &mig) != nil || mig.Up.SQL == "" || mig.Down.SQL == "" || mig.Up.SQL == mig.Down.SQL {
		t.Fatalf("migration: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/projects/ghost/migration", ""); w.Code != http.StatusNotFound {
		t.Errorf("migration of an unknown project: %d %s", w.Code, w.Body)
	}

	w = call(h, "GET", "/projects/"+other+"/match", "")
	var m struct {
		SQL              string
		Skipped, Deletes []string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || w.Code != http.StatusOK || !strings.Contains(m.SQL, `CREATE TABLE "loans"`) || m.Skipped == nil || m.Deletes == nil {
		t.Fatalf("match: %d %s", w.Code, w.Body)
	}
	body, _ := json.Marshal(map[string]string{"sql": "DROP TABLE loans;"})
	if w := call(h, "POST", "/projects/"+other+"/match", string(body)); w.Code != http.StatusConflict {
		t.Errorf("other SQL than the script: %d %s", w.Code, w.Body)
	}
	body, _ = json.Marshal(map[string]string{"sql": m.SQL})
	if w := call(h, "POST", "/projects/"+other+"/match", string(body)); w.Code != http.StatusCreated {
		t.Fatalf("run match: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/projects/"+other+"/compare", ""); !strings.Contains(w.Body.String(), `"tables":[]`) {
		t.Errorf("after matching: %s", w.Body)
	}
}

func TestSnapshots(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "a.db")
	w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"shop"}`)
	var conn struct{ ProjectID string }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &conn) != nil || conn.ProjectID == "" {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/query", `{"sql":"CREATE TABLE books (id INTEGER PRIMARY KEY)","confirmed":true}`); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	base := "/projects/" + conn.ProjectID + "/snapshots"
	if w := call(h, "GET", base, ""); strings.TrimSpace(w.Body.String()) != `{"snapshots":[]}` {
		t.Fatalf("none yet: %d %s", w.Code, w.Body)
	}
	w = call(h, "POST", base, `{"name":"before"}`)
	var snap struct {
		ID     string
		Tables int
	}
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &snap) != nil || snap.ID == "" || snap.Tables != 1 {
		t.Fatalf("take: %d %s", w.Code, w.Body)
	}
	if w := call(h, "POST", "/query", `{"sql":"CREATE TABLE reviews (id INTEGER PRIMARY KEY)","confirmed":true}`); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	one := base + "/" + snap.ID
	if w := call(h, "GET", one+"/compare", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"name":"reviews"`) || !strings.Contains(w.Body.String(), `"schemas":[]`) {
		t.Fatalf("compare: %d %s", w.Code, w.Body)
	}
	w = call(h, "GET", one+"/migration", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"up":{"sql":"DROP TABLE \"reviews\";"`) || !strings.Contains(w.Body.String(), `"down":{"sql":"CREATE TABLE \"reviews\"`) {
		t.Fatalf("migration: %d %s", w.Code, w.Body)
	}
	w = call(h, "GET", one+"/match", "")
	var m struct{ SQL string }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &m) != nil || !strings.Contains(m.SQL, `DROP TABLE "reviews";`) {
		t.Fatalf("match: %d %s", w.Code, w.Body)
	}
	sql, _ := json.Marshal(m.SQL)
	if w := call(h, "POST", one+"/match", `{"sql":`+string(sql)+`}`); w.Code != http.StatusCreated {
		t.Fatalf("go back: %d %s", w.Code, w.Body)
	}
	for _, c := range []struct {
		method, path, body string
		want               int
	}{
		{"POST", base, `{"name":"BEFORE"}`, http.StatusConflict},
		{"POST", base, `{"name":" "}`, http.StatusBadRequest},
		{"POST", "/projects/ghost/snapshots", `{"name":"a"}`, http.StatusNotFound},
		{"GET", base + "/nope/compare", "", http.StatusNotFound},
		{"GET", base + "/..%2F..%2Fprojects/compare", "", http.StatusNotFound},
		{"DELETE", one, "", http.StatusNoContent},
		{"DELETE", one, "", http.StatusNotFound},
	} {
		if w := call(h, c.method, c.path, c.body); w.Code != c.want {
			t.Errorf("%s %s %s: %d %s, want %d", c.method, c.path, c.body, w.Code, w.Body, c.want)
		}
	}
}

func TestCompareRows(t *testing.T) {
	h := newAPI(t)
	connectTo := func(name string, sql ...string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name+".db")
		w := call(h, "POST", "/connect", `{"uri":"sqlite://`+path+`","name":"`+name+`","create":true}`)
		var res struct{ ProjectID string }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res.ProjectID == "" {
			t.Fatalf("connect %s: %d %s", name, w.Code, w.Body)
		}
		for _, q := range sql {
			if w := call(h, "POST", "/query", `{"sql":"`+q+`","confirmed":true}`); w.Code != http.StatusOK {
				t.Fatalf("%s: %d %s", q, w.Code, w.Body)
			}
		}
		return res.ProjectID
	}
	other := connectTo("other", "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT)", "INSERT INTO pets VALUES (1, 'Rex'), (2, 'Tom')")
	connectTo("here", "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT)", "INSERT INTO pets VALUES (1, 'Rex'), (2, 'Tom'), (3, 'Kit')")

	w := call(h, "GET", "/projects/"+other+"/compare/rows", "")
	var got struct {
		There  struct{ Name string }
		Tables []struct {
			Name                string
			Counts              struct{ Changed, OnlyHere, OnlyThere int }
			Changed             []any
			OnlyHere, OnlyThere [][]any
			NotCompared         []string
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
		t.Fatalf("compare rows: %d %s", w.Code, w.Body)
	}
	if got.There.Name != "other" || len(got.Tables) != 1 || got.Tables[0].Counts.OnlyHere != 1 || got.Tables[0].Counts.OnlyThere != 0 || got.Tables[0].OnlyThere == nil ||
		got.Tables[0].Changed == nil || got.Tables[0].NotCompared == nil {
		t.Fatalf("compare rows = %s", w.Body)
	}
	if w := call(h, "GET", "/projects/ghost/compare/rows", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown project: %d %s", w.Code, w.Body)
	}

	w = call(h, "GET", "/projects/"+other+"/match/rows", "")
	var m struct {
		SQL     string
		Deletes []struct {
			Table string
			Rows  int
		}
		Skipped []string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || w.Code != http.StatusOK || m.SQL != `DELETE FROM "pets" WHERE "id" = 3;` || m.Skipped == nil || len(m.Deletes) != 1 {
		t.Fatalf("match rows: %d %s", w.Code, w.Body)
	}
	body, _ := json.Marshal(map[string]string{"sql": "DELETE FROM pets;"})
	if w := call(h, "POST", "/projects/"+other+"/match/rows", string(body)); w.Code != http.StatusConflict {
		t.Errorf("other SQL than the script: %d %s", w.Code, w.Body)
	}
	body, _ = json.Marshal(map[string]string{"sql": m.SQL})
	if w := call(h, "POST", "/projects/"+other+"/match/rows", string(body)); w.Code != http.StatusCreated {
		t.Fatalf("run match rows: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/projects/"+other+"/compare/rows", ""); !strings.Contains(w.Body.String(), `"counts":{"changed":0,"onlyHere":0,"onlyThere":0}`) {
		t.Errorf("after matching: %s", w.Body)
	}
	if w := call(h, "GET", "/projects/"+other+"/match/rows", ""); !strings.Contains(w.Body.String(), `"sql":"","statements":0,"deletes":[],"skipped":[]`) {
		t.Errorf("nothing left to match: %s", w.Body)
	}
}
