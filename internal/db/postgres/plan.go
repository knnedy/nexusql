package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Explain reads EXPLAIN (FORMAT JSON); measuring adds ANALYZE inside a read-only transaction.
func (p *provider) Explain(ctx context.Context, st sqlscan.Statement, opts db.ExplainOptions) (db.Plan, error) {
	options := "FORMAT JSON"
	if opts.Measure {
		options += ", ANALYZE"
	}
	out, err := p.explainText(ctx, "EXPLAIN ("+options+") "+st.Text, opts)
	if err != nil {
		return db.Plan{}, err
	}
	var doc []struct {
		Plan          node    `json:"Plan"`
		ExecutionTime float64 `json:"Execution Time"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil || len(doc) == 0 {
		return db.Plan{}, fmt.Errorf("explain: unexpected plan: %v", err)
	}
	plan := db.Plan{Steps: []db.PlanStep{doc[0].Plan.step()}, Costs: true, Measured: opts.Measure, Time: doc[0].ExecutionTime}
	if opts.Measure { // it ran once; its own text would mean running it again
		var pretty []any
		_ = json.Unmarshal([]byte(out), &pretty)
		b, _ := json.MarshalIndent(pretty, "", "  ")
		plan.Raw = string(b)
	} else if plan.Raw, err = p.explainText(ctx, "EXPLAIN "+st.Text, opts); err != nil {
		return db.Plan{}, err
	}
	return plan, nil
}

// explainText runs one EXPLAIN read-only and joins the lines it returns.
func (p *provider) explainText(ctx context.Context, sql string, opts db.ExplainOptions) (string, error) {
	stmts := sqlscan.Split(sql, sqlscan.Postgres)
	if len(stmts) != 1 {
		return "", fmt.Errorf("explain: one statement at a time")
	}
	res, err := p.ExecuteScript(ctx, stmts, db.ScriptOptions{ReadOnly: true, Schema: opts.Schema})
	if err != nil {
		return "", err
	}
	lines := make([]string, 0, len(res.Rows))
	for _, r := range res.Rows {
		if len(r) == 0 {
			continue
		}
		switch v := r[0].(type) {
		case string:
			lines = append(lines, v)
		default: // the JSON plan, decoded
			b, err := json.Marshal(v)
			if err != nil {
				return "", err
			}
			lines = append(lines, string(b))
		}
	}
	return strings.Join(lines, "\n"), nil
}

type node struct {
	NodeType     string   `json:"Node Type"`
	JoinType     string   `json:"Join Type"`
	Strategy     string   `json:"Strategy"`
	Relation     string   `json:"Relation Name"`
	Alias        string   `json:"Alias"`
	Index        string   `json:"Index Name"`
	TotalCost    float64  `json:"Total Cost"`
	PlanRows     float64  `json:"Plan Rows"`
	ActualRows   *float64 `json:"Actual Rows"`
	ActualLoops  float64  `json:"Actual Loops"`
	ActualTime   *float64 `json:"Actual Total Time"`
	Filter       string   `json:"Filter"`
	IndexCond    string   `json:"Index Cond"`
	HashCond     string   `json:"Hash Cond"`
	MergeCond    string   `json:"Merge Cond"`
	JoinFilter   string   `json:"Join Filter"`
	RecheckCond  string   `json:"Recheck Cond"`
	SortKey      []string `json:"Sort Key"`
	GroupKey     []string `json:"Group Key"`
	SortMethod   string   `json:"Sort Method"`
	RemovedByFil *float64 `json:"Rows Removed by Filter"`
	Workers      float64  `json:"Workers Launched"`
	Plans        []node   `json:"Plans"`
}

func (n node) step() db.PlanStep { return n.stepIn(1, 1) }

// stepIn reads n where procs processes run it side by side, each a loop of its own, and
// the planner expects it to run runs times (the inner side of a nested loop).
func (n node) stepIn(procs, runs float64) db.PlanStep {
	s := db.PlanStep{
		Op: sentence(n.NodeType), Table: n.Relation, Alias: n.Alias, Index: n.Index, Filter: n.Filter,
		FullScan: n.NodeType == "Seq Scan",
	}
	if n.Alias == n.Relation {
		s.Alias = ""
	}
	rows, cost := n.PlanRows, n.TotalCost*runs // Postgres prices one run
	s.Rows, s.Cost = &rows, &cost
	if n.JoinType != "" && n.JoinType != "Inner" {
		s.Detail = append(s.Detail, strings.ToLower(n.JoinType)+" join")
	}
	for _, c := range []string{n.IndexCond, n.HashCond, n.MergeCond, n.JoinFilter, n.RecheckCond} {
		if c != "" {
			s.Detail = append(s.Detail, c)
		}
	}
	if len(n.SortKey) > 0 {
		s.Detail = append(s.Detail, "by "+strings.Join(n.SortKey, ", "))
	}
	if len(n.GroupKey) > 0 {
		s.Detail = append(s.Detail, "group by "+strings.Join(n.GroupKey, ", "))
	}
	if n.SortMethod != "" {
		s.Detail = append(s.Detail, n.SortMethod)
	}
	if n.ActualRows != nil {
		// Postgres times one loop on average; a process's loops run one after another.
		s.Actual, s.Loops = n.ActualRows, max(n.ActualLoops, 1)/procs
		if n.ActualTime != nil {
			t := *n.ActualTime * s.Loops
			s.Time = &t
		}
		if procs > 1 && s.Loops <= 1 {
			s.Loops = 1
			s.Detail = append(s.Detail, fmt.Sprintf("%.0f processes; rows are per process", procs))
		}
		if n.RemovedByFil != nil && *n.RemovedByFil > 0 {
			s.Detail = append(s.Detail, fmt.Sprintf("%.0f rows dropped by the filter", *n.RemovedByFil))
		}
	}
	inner := procs
	if n.Workers > 0 { // a Gather: its workers and the leader share what is under it
		inner = n.Workers + 1
	}
	for i, c := range n.Plans {
		r := runs
		if n.NodeType == "Nested Loop" && i == 1 { // once for each row of the outer side
			r *= max(n.Plans[0].PlanRows, 1)
		}
		s.Children = append(s.Children, c.stepIn(inner, r))
	}
	return s
}

// sentence is "Seq Scan" as "Seq scan".
func sentence(s string) string {
	if s == "" {
		return s
	}
	return s[:1] + strings.ToLower(s[1:])
}
