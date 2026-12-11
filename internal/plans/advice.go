// Package plans reads a query plan for the one thing worth saying about it.
package plans

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
)

// BigTable is the size from which reading a whole table to keep a few rows is worth an index.
const BigTable = 10_000

// Advice is about one step: an index to add, statistics to refresh, or a small table read whole.
type Advice struct {
	Kind      string  `json:"kind"` // "index", "stale" or "small"
	Step      []int   `json:"step"` // the path to the step, from the first root
	Table     string  `json:"table"`
	Column    string  `json:"column,omitempty"`
	SQL       string  `json:"sql,omitempty"`       // the fix, for the editor; never run here
	Share     float64 `json:"share,omitempty"`     // the step's own share of the cost or time, 0 to 1
	TableRows int64   `json:"tableRows,omitempty"` // rows in the table
	Rows      float64 `json:"rows,omitempty"`      // rows the step keeps
	Guess     float64 `json:"guess,omitempty"`     // stale: rows expected
	Got       float64 `json:"got,omitempty"`       // stale: rows there were
}

// Input is a plan and what the studio knows around it.
type Input struct {
	Plan   db.Plan
	SQL    string
	Schema *db.Schema
	Counts map[string]db.RowCount
	Quoter db.Quoter
	// Statistics refreshes a table's statistics, %s the quoted table.
	Statistics string
}

var (
	ident = "(?:\"[^\"]+\"|`[^`]+`|\\[[^\\]]+\\]|[A-Za-z_][\\w$]*)"
	// FROM, JOIN and the comma of FROM a, b; names that are no table of the schema are dropped.
	fromJoin  = regexp.MustCompile(`(?i)(?:\bFROM|\bJOIN|,)\s*(` + ident + `(?:\.` + ident + `)?)`)
	aliasNext = regexp.MustCompile(`^\s+(?:(?i:AS)\s+)?(` + ident + `)`)
	compared  = regexp.MustCompile(`(?i)(?:(` + ident + `)\.)?(` + ident + `)\s*(?:=|<>|!=|<=|>=|<|>|\bIN\b|\bLIKE\b|\bILIKE\b|\bBETWEEN\b|\bIS\b)`)
	whereTail = regexp.MustCompile(`(?is)\bWHERE\b(.*?)(?:\bGROUP\s+BY\b|\bORDER\s+BY\b|\bLIMIT\b|\bHAVING\b|\bWINDOW\b|$)`)
)

func bare(name string) string { return strings.Trim(name, "\"`[]") }

// aliases maps each name a table goes by in sql to the table, for tables in schema.
func aliases(sql string, schema *db.Schema) map[string]string {
	out := map[string]string{}
	// The alias is read apart, so a keyword after a name ("a.name FROM t") is left to match;
	// a keyword read as an alias ("FROM t WHERE") names no step.
	for _, at := range fromJoin.FindAllStringSubmatchIndex(sql, -1) {
		parts := strings.Split(sql[at[2]:at[3]], ".")
		table := bare(parts[len(parts)-1])
		if _, ok := schema.Table(table); !ok {
			continue
		}
		out[table] = table
		if a := aliasNext.FindStringSubmatch(sql[at[1]:]); a != nil {
			out[bare(a[1])] = table
		}
	}
	return out
}

// Resolve names the table of each step that reads one by its alias only.
func Resolve(plan *db.Plan, sql string, schema *db.Schema) {
	names := aliases(sql, schema)
	var walk func(steps []db.PlanStep)
	walk = func(steps []db.PlanStep) {
		for i := range steps {
			if steps[i].Table == "" && steps[i].Alias != "" {
				steps[i].Table = names[steps[i].Alias]
			}
			walk(steps[i].Children)
		}
	}
	walk(plan.Steps)
}

type found struct {
	step db.PlanStep
	path []int
}

func each(steps []db.PlanStep, path []int, visit func(found)) {
	for i, s := range steps {
		p := append(slices.Clone(path), i)
		visit(found{s, p})
		each(s.Children, p, visit)
	}
}

// Advise picks what to say: an index for a big table read whole, then a guess far off, then a
// small table read whole; nil when there is nothing to say.
func Advise(in Input) *Advice {
	var index, stale, small *Advice
	each(in.Plan.Steps, nil, func(f found) {
		s := f.step
		t, ok := in.Schema.Table(s.Table)
		if !ok {
			return
		}
		rows := in.Counts[t.Name].Rows
		if s.FullScan && rows >= BigTable {
			if col := filterColumn(s, t, in.SQL); col != "" && !leads(t, col) && (index == nil || rows > index.TableRows) {
				index = &Advice{Kind: "index", Step: f.path, Table: t.Name, Column: col, TableRows: rows,
					SQL: createIndex(in.Quoter, in.Schema, t, col), Share: share(in.Plan, s), Rows: kept(s)}
			}
		}
		if s.FullScan && rows < BigTable && (small == nil || rows > small.TableRows) {
			small = &Advice{Kind: "small", Step: f.path, Table: t.Name, TableRows: rows}
		}
		if in.Plan.Measured && s.Rows != nil && s.Actual != nil && off(*s.Rows, *s.Actual) && (stale == nil || ratio(*s.Rows, *s.Actual) > ratio(stale.Guess, stale.Got)) {
			stale = &Advice{Kind: "stale", Step: f.path, Table: t.Name, Guess: *s.Rows, Got: *s.Actual, Share: share(in.Plan, s), TableRows: rows}
			if in.Statistics != "" {
				stale.SQL = fmt.Sprintf(in.Statistics, in.Quoter.QuoteTable(t))
			}
		}
	})
	for _, a := range []*Advice{index, stale, small} {
		if a != nil {
			return a
		}
	}
	return nil
}

// off: the guess and the rows there were differ tenfold, over enough rows to matter.
func off(guess, got float64) bool { return max(guess, got) >= 100 && ratio(guess, got) >= 10 }

func ratio(a, b float64) float64 { return max(a, b) / max(min(a, b), 1) }

// filterColumn is the first column of t the step's filter, else the statement's WHERE, compares.
func filterColumn(s db.PlanStep, t db.Table, sql string) string {
	text := s.Filter
	if text == "" {
		if m := whereTail.FindStringSubmatch(sql); m != nil {
			text = m[1]
		}
	}
	for _, m := range compared.FindAllStringSubmatch(text, -1) {
		if q := bare(m[1]); q != "" && q != s.Alias && q != t.Name {
			continue
		}
		if f, ok := t.Field(bare(m[2])); ok {
			return f.Name
		}
	}
	return ""
}

// leads: an index, unique key or the primary key already starts with col.
func leads(t db.Table, col string) bool {
	for _, ix := range t.Indexes {
		if len(ix.Columns) > 0 && ix.Columns[0] == col {
			return true
		}
	}
	for _, u := range t.UniqueKeys {
		if len(u.Columns) > 0 && u.Columns[0] == col {
			return true
		}
	}
	for _, f := range t.Fields {
		if f.IsPrimaryKey {
			return f.Name == col // the key's first column
		}
	}
	return false
}

func createIndex(q db.Quoter, schema *db.Schema, t db.Table, col string) string {
	taken := map[string]bool{}
	for _, tb := range schema.Tables {
		for _, ix := range tb.Indexes {
			taken[ix.Name] = true
		}
		for _, u := range tb.UniqueKeys {
			taken[u.Name] = true
		}
	}
	name := t.Name + "_" + col + "_idx"
	for n := 2; taken[name]; n++ {
		name = fmt.Sprintf("%s_%s_idx%d", t.Name, col, n)
	}
	return "CREATE INDEX " + q.QuoteIdentifier(name) + " ON " + q.QuoteTable(t) + " (" + q.QuoteIdentifier(col) + ")"
}

// share is s's own part of the whole: its cost or time less its inputs'; 0 when unknown.
func share(plan db.Plan, s db.PlanStep) float64 {
	pick := func(st db.PlanStep) *float64 {
		if plan.Measured {
			return st.Time
		}
		return st.Cost
	}
	var total float64
	for _, root := range plan.Steps {
		if v := pick(root); v != nil {
			total += *v
		}
	}
	own := pick(s)
	if own == nil || total <= 0 {
		return 0
	}
	v := *own
	for _, c := range s.Children {
		if cv := pick(c); cv != nil {
			v -= *cv
		}
	}
	return max(v, 0) / total
}

// kept is the rows the step keeps: real when measured, else expected.
func kept(s db.PlanStep) float64 {
	switch {
	case s.Actual != nil:
		return *s.Actual
	case s.Rows != nil:
		return *s.Rows
	}
	return 0
}
