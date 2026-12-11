package studio_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/studio"
)

func TestDump(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	if _, err := s.Query(ctx, `CREATE TABLE notes (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users (id), body TEXT)`, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Query(ctx, `INSERT INTO notes (user_id, body) VALUES (1, 'hi')`, true); err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, q studio.DumpQuery) string {
		t.Helper()
		write, err := s.Dump(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := write(&b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	t.Run("every table, rows only", func(t *testing.T) {
		out := run(t, studio.DumpQuery{})
		if !strings.Contains(out, "'a@x.io'") || !strings.Contains(out, "'hi'") || strings.Contains(out, "CREATE TABLE") {
			t.Errorf("dump:\n%s", out)
		}
		if strings.Index(out, `INSERT INTO "users"`) > strings.Index(out, `INSERT INTO "notes"`) {
			t.Errorf("notes before the users it points to:\n%s", out)
		}
	})
	t.Run("chosen tables with the schema, limited", func(t *testing.T) {
		out := run(t, studio.DumpQuery{Tables: []string{"users"}, Schema: true, Limit: 1})
		if !strings.Contains(out, `CREATE TABLE "users"`) || strings.Contains(out, "notes") ||
			strings.Contains(out, "b@x.io") || !strings.Contains(out, "-- 1 more row in the download") {
			t.Errorf("dump:\n%s", out)
		}
	})
	t.Run("an unknown table is refused before anything is written", func(t *testing.T) {
		if _, err := s.Dump(ctx, studio.DumpQuery{Tables: []string{"nope"}}); !errors.Is(err, studio.ErrInvalid) {
			t.Errorf("err = %v, want ErrInvalid", err)
		}
	})
	t.Run("no connection", func(t *testing.T) {
		if _, err := newService(t).Dump(ctx, studio.DumpQuery{}); err == nil {
			t.Error("dumped without a connection")
		}
	})
}
