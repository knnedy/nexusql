package sqlite

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Explain reads EXPLAIN QUERY PLAN: the steps and their nesting, without costs.
func (p *provider) Explain(ctx context.Context, st sqlscan.Statement, opts db.ExplainOptions) (db.Plan, error) {
	if opts.Measure {
		return db.Plan{}, db.ErrCannotMeasure
	}
	stmts := sqlscan.Split("EXPLAIN QUERY PLAN "+st.Text, sqlscan.SQLite)
	if len(stmts) != 1 {
		return db.Plan{}, fmt.Errorf("explain: one statement at a time")
	}
	res, err := p.ExecuteScript(ctx, stmts, db.ScriptOptions{ReadOnly: true, Schema: opts.Schema})
	if err != nil {
		return db.Plan{}, err
	}
	type row struct {
		id, parent int64
		step       db.PlanStep
	}
	var rows []row
	for _, r := range res.Rows {
		if len(r) < 4 {
			continue
		}
		id, _ := r[0].(int64)
		parent, _ := r[1].(int64)
		rows = append(rows, row{id, parent, step(fmt.Sprint(r[3]))})
	}
	var build func(parent int64) []db.PlanStep
	build = func(parent int64) []db.PlanStep {
		var out []db.PlanStep
		for _, r := range rows {
			if r.parent == parent {
				s := r.step
				s.Children = build(r.id)
				out = append(out, s)
			}
		}
		return out
	}
	steps := build(0)
	return db.Plan{Steps: steps, Raw: "QUERY PLAN\n" + rawTree(steps, "")}, nil
}

var (
	// SCAN b, SCAN TABLE books AS b (older SQLite), SEARCH a USING INDEX ix (x=?)
	readStep = regexp.MustCompile(`^(SCAN|SEARCH)\s+(?:TABLE\s+)?(\S+)(?:\s+AS\s+(\S+))?(?:\s+(USING\s+.*))?$`)
	usingIdx = regexp.MustCompile(`USING (?:COVERING |AUTOMATIC (?:PARTIAL )?COVERING )?INDEX (\S+)`)
)

// step turns one detail line into a step; lines that read no table keep their words.
func step(detail string) db.PlanStep {
	m := readStep.FindStringSubmatch(detail)
	if m == nil {
		return db.PlanStep{Op: sentence(detail), Detail: []string{detail}}
	}
	s := db.PlanStep{Op: sentence(m[1]), Alias: m[2]}
	if m[3] != "" { // older SQLite names the table, then the alias
		s.Table, s.Alias = m[2], m[3]
	}
	if m[4] != "" {
		s.Detail = []string{strings.ToLower(m[4])}
		if i := usingIdx.FindStringSubmatch(m[4]); i != nil {
			s.Index = i[1]
		}
	}
	s.FullScan = m[1] == "SCAN" && s.Index == ""
	return s
}

// sentence is "USE TEMP B-TREE" as "Use temp b-tree".
func sentence(s string) string {
	s = strings.ToLower(s)
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// rawTree draws the steps the way the sqlite3 shell does.
func rawTree(steps []db.PlanStep, indent string) string {
	var b strings.Builder
	for i, s := range steps {
		branch, next := "|--", "|  "
		if i == len(steps)-1 {
			branch, next = "`--", "   "
		}
		b.WriteString(indent + branch + rawLine(s) + "\n")
		b.WriteString(rawTree(s.Children, indent+next))
	}
	return b.String()
}

func rawLine(s db.PlanStep) string {
	if s.Alias == "" {
		return strings.Join(s.Detail, " ")
	}
	words := []string{strings.ToUpper(s.Op), s.Alias}
	if s.Table != "" {
		words = []string{strings.ToUpper(s.Op), s.Table, "AS", s.Alias}
	}
	if len(s.Detail) > 0 {
		words = append(words, strings.ToUpper(s.Detail[0]))
	}
	return strings.Join(words, " ")
}
