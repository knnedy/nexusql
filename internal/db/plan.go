package db

import "errors"

// ErrCannotMeasure: the database explains a statement but cannot run it and report how it went.
var ErrCannotMeasure = errors.New("this database cannot measure a plan, only describe it")

// ExplainOptions: Measure runs the statement (read-only) for real rows and times; Schema is
// the console's.
type ExplainOptions struct {
	Measure bool
	Schema  string
}

// Plan is how the database runs one statement, as a tree of steps.
type Plan struct {
	Steps    []PlanStep `json:"steps"` // the last step first; most plans have one
	Raw      string     `json:"raw"`   // as the database writes it
	Costs    bool       `json:"costs"` // steps carry the database's cost estimate
	Measured bool       `json:"measured"`
	Time     float64    `json:"time,omitempty"` // ms the measured run took
}

// PlanStep is one operation and the steps feeding it.
type PlanStep struct {
	Op string `json:"op"` // "Seq scan", "Hash join", "Sort"
	// Table is the table read, Alias the name the statement gives it; a database that prints
	// only the alias leaves Table empty.
	Table    string     `json:"table,omitempty"`
	Alias    string     `json:"alias,omitempty"`
	Index    string     `json:"index,omitempty"`
	Filter   string     `json:"filter,omitempty"` // the condition a read keeps rows by
	Detail   []string   `json:"detail,omitempty"` // conditions, keys and notes as printed
	FullScan bool       `json:"fullScan,omitempty"`
	Rows     *float64   `json:"rows,omitempty"`   // expected rows out, per run of the step
	Cost     *float64   `json:"cost,omitempty"`   // this step and its inputs over every run expected, in the database's units
	Actual   *float64   `json:"actual,omitempty"` // real rows out, per run
	Loops    float64    `json:"loops,omitempty"`  // how often the step ran
	Time     *float64   `json:"time,omitempty"`   // ms, this step and its inputs, every run
	Children []PlanStep `json:"children,omitempty"`
}
