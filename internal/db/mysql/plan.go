package mysql

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Explain reads MySQL's EXPLAIN FORMAT=TREE (EXPLAIN ANALYZE when measuring) and MariaDB's
// tabular EXPLAIN (ANALYZE), always in a read-only session.
func (p *provider) Explain(ctx context.Context, st sqlscan.Statement, opts db.ExplainOptions) (db.Plan, error) {
	prefix := "EXPLAIN FORMAT=TREE "
	switch {
	case p.maria && opts.Measure:
		prefix = "ANALYZE "
	case p.maria:
		prefix = "EXPLAIN "
	case opts.Measure:
		prefix = "EXPLAIN ANALYZE "
	}
	stmts := sqlscan.Split(prefix+st.Text, sqlscan.MySQL)
	if len(stmts) != 1 {
		return db.Plan{}, fmt.Errorf("explain: one statement at a time")
	}
	res, err := p.ExecuteScript(ctx, stmts, db.ScriptOptions{ReadOnly: true, Schema: opts.Schema})
	if err != nil {
		return db.Plan{}, err
	}
	if p.maria {
		return tabularPlan(res, opts.Measure), nil
	}
	var lines []string
	for _, r := range res.Rows {
		if len(r) > 0 {
			lines = append(lines, strings.Split(fmt.Sprint(r[0]), "\n")...)
		}
	}
	plan := treePlan(lines)
	plan.Raw, plan.Measured = strings.Join(lines, "\n"), opts.Measure
	return plan, nil
}

var (
	treeLine = regexp.MustCompile(strings.NewReplacer("N", `(\d+(?:\.\d+)?(?:e[+-]?\d+)?)`, "M", `\d+(?:\.\d+)?(?:e[+-]?\d+)?`).Replace(
		`^(\s*)-> (.*?)(?:\s+\(cost=N(?:\.\.N)? rows=N\))?(?:\s+\(actual time=M\.\.N rows=N loops=(\d+)\))?(?:\s+\(never executed\))?$`))
	readsOn = regexp.MustCompile(`^(.*?) on (\S+?)(?: using (\S+))?(?: (?:over )?(\(.*\)))?$`)
)

// treePlan nests FORMAT=TREE lines by their indent.
func treePlan(lines []string) db.Plan {
	type open struct {
		indent int
		step   *db.PlanStep
	}
	var roots []*db.PlanStep
	var stack []open
	for _, line := range lines {
		m := treeLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		s := treeStep(m)
		for len(stack) > 0 && stack[len(stack)-1].indent >= len(m[1]) {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			roots = append(roots, s)
		} else {
			parent := stack[len(stack)-1].step
			parent.Children = append(parent.Children, *s)
			s = &parent.Children[len(parent.Children)-1]
		}
		stack = append(stack, open{len(m[1]), s})
	}
	plan := db.Plan{Costs: true}
	for _, r := range roots {
		st := settle(*r)
		spread(&st, 1)
		plan.Steps = append(plan.Steps, st)
	}
	if len(plan.Steps) > 0 && plan.Steps[0].Time != nil {
		plan.Time = *plan.Steps[0].Time
	}
	return plan
}

// spread prices each step over every run expected: MySQL prices a nested loop's inner side
// once, and it runs for each row of the outer side.
func spread(s *db.PlanStep, runs float64) {
	if s.Cost != nil {
		c := *s.Cost * runs
		s.Cost = &c
	}
	for i := range s.Children {
		r := runs
		if strings.HasPrefix(s.Op, "Nested loop") && i == 1 && s.Children[0].Rows != nil {
			r *= max(*s.Children[0].Rows, 1)
		}
		spread(&s.Children[i], r)
	}
}

// settle gives a filter's condition to the table scan under it, where the rows are kept.
func settle(s db.PlanStep) db.PlanStep {
	for i := range s.Children {
		s.Children[i] = settle(s.Children[i])
	}
	if s.Op == "Filter" && len(s.Children) == 1 && s.Children[0].FullScan && len(s.Detail) > 0 {
		s.Children[0].Filter = s.Detail[0]
	}
	return s
}

func treeStep(m []string) *db.PlanStep {
	title := m[2]
	s := &db.PlanStep{Op: title}
	if op, detail, ok := strings.Cut(title, ": "); ok {
		s.Op, s.Detail = op, []string{detail}
		if op == "Sort" {
			s.Detail = []string{"by " + detail}
		}
	} else if r := readsOn.FindStringSubmatch(title); r != nil {
		s.Op, s.Alias, s.Index = r[1], strings.Trim(r[2], "`"), r[3]
		if r[4] != "" {
			s.Detail = []string{r[4]}
		}
		s.FullScan = r[1] == "Table scan"
	}
	s.Op = strings.ToUpper(s.Op[:1]) + s.Op[1:]
	if m[3] != "" {
		cost := num(m[3])
		if m[4] != "" { // first row..all rows
			cost = num(m[4])
		}
		rows := num(m[5])
		s.Cost, s.Rows = &cost, &rows
	}
	if m[7] != "" {
		actual, loops := num(m[7]), num(m[8])
		t := num(m[6]) * max(loops, 1) // MySQL times one run
		s.Actual, s.Loops, s.Time = &actual, loops, &t
	}
	return s
}

func num(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// tabularPlan reads MariaDB's EXPLAIN table: one step a table, in join order, no costs.
func tabularPlan(res db.QueryResult, measured bool) db.Plan {
	col := map[string]int{}
	for i, c := range res.Columns {
		col[strings.ToLower(c)] = i
	}
	get := func(r []any, name string) string {
		i, ok := col[name]
		if !ok || i >= len(r) || r[i] == nil {
			return ""
		}
		return fmt.Sprint(r[i])
	}
	plan := db.Plan{Measured: measured}
	var raw []string
	raw = append(raw, strings.Join(res.Columns, "\t"))
	for _, r := range res.Rows {
		cells := make([]string, len(r))
		for i, v := range r {
			if v == nil {
				cells[i] = "NULL"
			} else {
				cells[i] = fmt.Sprint(v)
			}
		}
		raw = append(raw, strings.Join(cells, "\t"))
		access := get(r, "type")
		s := db.PlanStep{Op: accessOp(access), Alias: get(r, "table"), Index: get(r, "key"), FullScan: access == "ALL"}
		if ref := get(r, "ref"); ref != "" {
			s.Detail = append(s.Detail, "by "+ref)
		}
		if extra := get(r, "extra"); extra != "" {
			s.Detail = append(s.Detail, strings.ToLower(extra))
		}
		if v := get(r, "rows"); v != "" {
			rows := num(v)
			s.Rows = &rows
		}
		if v := get(r, "r_rows"); v != "" && measured {
			actual := num(v)
			s.Actual, s.Loops = &actual, 1
		}
		plan.Steps = append(plan.Steps, s)
	}
	plan.Raw = strings.Join(raw, "\n")
	return plan
}

// accessOp names MariaDB's access type the way the other databases name the step.
func accessOp(t string) string {
	switch t {
	case "ALL":
		return "Table scan"
	case "index":
		return "Index scan"
	case "range":
		return "Index range scan"
	case "ref", "ref_or_null", "eq_ref", "fulltext", "index_merge":
		return "Index lookup"
	case "const", "system":
		return "Single row"
	case "":
		return "Step"
	}
	return t
}
