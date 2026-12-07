package dbtest

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

// insert runs InsertRow with named columns; a nil value writes NULL.
func insert(t *testing.T, p db.Provider, table string, values map[string]*string) (map[string]any, error) {
	t.Helper()
	tbl := tableOf(t, p, table)
	var cols []db.ColumnValue
	for _, f := range tbl.Fields {
		if v, ok := values[f.Name]; ok {
			cols = append(cols, db.ColumnValue{Field: f, Value: v})
		}
	}
	return p.InsertRow(context.Background(), tbl, cols)
}

// remove runs DeleteRows on the rows of table whose pk is each of ids.
func remove(t *testing.T, p db.Provider, table, pk string, ids ...string) error {
	t.Helper()
	tbl := tableOf(t, p, table)
	keys := make([][]db.KeyValue, len(ids))
	for i, id := range ids {
		keys[i] = []db.KeyValue{{Field: fieldOf(t, tbl, pk), Value: id}}
	}
	return p.DeleteRows(context.Background(), tbl, keys)
}

func ptr(s string) *string { return &s }

func testInsert(t *testing.T, h Harness) {
	p := setup(t, h)

	t.Run("adds a row; left-out columns take their default and the key comes back", func(t *testing.T) {
		key, err := insert(t, p, "users", map[string]*string{"email": ptr("dee@example.com")})
		if err != nil {
			t.Fatal(err)
		}
		if got := str(key["id"]); got != "4" {
			t.Fatalf("key = %v, want id 4", key)
		}
		_, rows, err := lookup(t, p, "users", "id", "4")
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || str(rows[0]["email"]) != "dee@example.com" || rows[0]["name"] != nil {
			t.Fatalf("row 4 = %v, want dee@example.com with no name", rows)
		}
	})

	t.Run("a chosen key leaves the database's own numbering clear of it", func(t *testing.T) {
		key, err := insert(t, p, "users", map[string]*string{"email": ptr("seq1@example.com")})
		if err != nil {
			t.Fatal(err)
		}
		id, err := strconv.Atoi(str(key["id"]))
		if err != nil {
			t.Fatalf("key = %v: %v", key, err)
		}
		next := strconv.Itoa(id + 1)
		if _, err := insert(t, p, "users", map[string]*string{"id": ptr(next), "email": ptr("seq2@example.com")}); err != nil {
			t.Fatal(err)
		}
		key, err = insert(t, p, "users", map[string]*string{"email": ptr("seq3@example.com")})
		if err != nil {
			t.Fatalf("the next numbered row collided with the chosen id %s: %v", next, err)
		}
		if got := str(key["id"]); got == next {
			t.Fatalf("numbered row got the chosen id %s", next)
		}
	})

	t.Run("rows with chosen keys in one transaction leave the numbering clear once committed", func(t *testing.T) {
		users := tableOf(t, p, "users")
		key, err := insert(t, p, "users", map[string]*string{"email": ptr("tx1@example.com")})
		if err != nil {
			t.Fatal(err)
		}
		id, _ := strconv.Atoi(str(key["id"]))
		fields := []db.Field{fieldOf(t, users, "id"), fieldOf(t, users, "email")}
		ctx := context.Background()
		tx, err := p.BeginSeedTx(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for i := 1; i <= 2; i++ {
			if _, err := tx.Insert(ctx, users, fields, []*string{ptr(strconv.Itoa(id + i)), ptr("tx" + strconv.Itoa(i+1) + "@example.com")}, nil); err != nil {
				_ = tx.Rollback(ctx)
				t.Fatal(err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := insert(t, p, "users", map[string]*string{"email": ptr("tx4@example.com")}); err != nil {
			t.Fatalf("the next numbered row collided with a chosen id: %v", err)
		}
	})

	t.Run("writes NULL for a nil value", func(t *testing.T) {
		if _, err := insert(t, p, "users", map[string]*string{"email": ptr("eve@example.com"), "name": nil}); err != nil {
			t.Fatal(err)
		}
		_, rows, err := lookup(t, p, "users", "email", "eve@example.com")
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0]["name"] != nil {
			t.Fatalf("eve = %v, want name NULL", rows)
		}
	})

	t.Run("converts text to the column's type", func(t *testing.T) {
		key, err := insert(t, p, "posts", map[string]*string{"user_id": ptr("2"), "title": ptr("By Bob")})
		if err != nil {
			t.Fatal(err)
		}
		_, rows, err := lookup(t, p, "posts", "id", str(key["id"]))
		if err != nil || len(rows) != 1 || str(rows[0]["user_id"]) != "2" {
			t.Fatalf("new post = %v (%v), want user_id 2", rows, err)
		}
	})

	t.Run("cannot point a foreign key at no row", func(t *testing.T) {
		if _, err := insert(t, p, "posts", map[string]*string{"user_id": ptr("999"), "title": ptr("x")}); err == nil {
			t.Fatal("a post by user 999 was added, but no user 999 exists")
		}
	})

	t.Run("refuses a row without a required column", func(t *testing.T) {
		if _, err := insert(t, p, "users", map[string]*string{"name": ptr("No email")}); err == nil {
			t.Fatal("a user without an email was added")
		}
	})

	t.Run("adds a row of nothing but defaults", func(t *testing.T) {
		mustExec(t, p, `CREATE TABLE blank (note VARCHAR(40))`)
		key, err := insert(t, p, "blank", nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(key) != 0 {
			t.Fatalf("key = %v, want none: blank has no primary key", key)
		}
		if _, _, total, err := page(t, p, "blank", 10, 0, "note", db.SortAsc, ""); err != nil || total != 1 {
			t.Fatalf("blank has %d rows (%v), want 1", total, err)
		}
	})
}

func testDelete(t *testing.T, h Harness) {
	p := setup(t, h)

	t.Run("a foreign key pointing at the row stops it", func(t *testing.T) {
		if err := remove(t, p, "users", "id", "3"); err == nil {
			t.Fatal("user 3 was deleted while post 3 still points at it")
		}
	})

	t.Run("deletes all or none: one missing key keeps every row", func(t *testing.T) {
		err := remove(t, p, "posts", "id", "3", "999")
		if !errors.Is(err, db.ErrRowNotFound) {
			t.Fatalf("err = %v, want ErrRowNotFound", err)
		}
		if _, rows, err := lookup(t, p, "posts", "id", "3"); err != nil || len(rows) != 1 {
			t.Fatalf("post 3 = %v (%v), want it kept", rows, err)
		}
	})

	t.Run("deletes the rows with the given keys", func(t *testing.T) {
		if err := remove(t, p, "posts", "id", "1", "2"); err != nil {
			t.Fatal(err)
		}
		_, rows, total, err := page(t, p, "posts", 10, 0, "id", db.SortAsc, "")
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || str(rows[0]["id"]) != "3" {
			t.Fatalf("posts left = %v, want only post 3", rows)
		}
	})
}
