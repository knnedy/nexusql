package studio_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/studio"
)

func TestExplain(t *testing.T) {
	ctx := context.Background()
	s := connected(t)
	for _, q := range []string{
		`CREATE TABLE big (id INTEGER PRIMARY KEY, tag TEXT)`,
		`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 12000) INSERT INTO big (tag) SELECT 'tag ' || (i % 50) FROM n`,
	} {
		if _, err := s.Query(ctx, q, true); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("a big table read whole gets an index", func(t *testing.T) {
		res, err := s.Explain(ctx, studio.ExplainQuery{SQL: `SELECT * FROM big b WHERE b.tag = 'tag 7'`})
		if err != nil {
			t.Fatal(err)
		}
		a := res.Advice
		if a == nil || a.Kind != "index" || a.SQL != `CREATE INDEX "big_tag_idx" ON "big" ("tag")` || a.TableRows != 12000 {
			t.Fatalf("advice %+v", a)
		}
		if res.Steps[0].Table != "big" || res.CanMeasure || res.Raw == "" {
			t.Errorf("plan %+v", res)
		}
		if _, err := s.Query(ctx, a.SQL, true); err != nil {
			t.Fatal(err)
		}
		res, err = s.Explain(ctx, studio.ExplainQuery{SQL: `SELECT * FROM big b WHERE b.tag = 'tag 7'`})
		if err != nil || res.Advice != nil {
			t.Errorf("after the index: %+v %v", res.Advice, err)
		}
	})
	t.Run("a small table read whole is fine", func(t *testing.T) {
		res, err := s.Explain(ctx, studio.ExplainQuery{SQL: `SELECT * FROM users WHERE email = 'a@x.io'`})
		if err != nil || res.Advice == nil || res.Advice.Kind != "small" || res.Advice.Table != "users" {
			t.Fatalf("%+v %v", res.Advice, err)
		}
	})
	for name, q := range map[string]struct {
		sql     string
		measure bool
		says    string
	}{
		"two statements":      {`SELECT 1; SELECT 2`, false, "one statement at a time"},
		"nothing":             {`  `, false, "write a statement"},
		"an EXPLAIN":          {`EXPLAIN SELECT 1`, false, "already an EXPLAIN"},
		"measuring on SQLite": {`SELECT * FROM users`, true, "cannot measure"},
		"measuring a write":   {`DELETE FROM users`, true, "only statements that read"},
		"a missing column":    {`SELECT nope FROM users`, false, "nope"},
	} {
		t.Run(name+" is refused", func(t *testing.T) {
			_, err := s.Explain(ctx, studio.ExplainQuery{SQL: q.sql, Measure: q.measure})
			if !errors.Is(err, studio.ErrInvalid) || !strings.Contains(fmt.Sprint(err), q.says) {
				t.Errorf("err = %v, want ErrInvalid saying %q", err, q.says)
			}
		})
	}
	t.Run("no connection", func(t *testing.T) {
		if _, err := newService(t).Explain(ctx, studio.ExplainQuery{SQL: "SELECT 1"}); err == nil {
			t.Error("explained without a connection")
		}
	})
}
