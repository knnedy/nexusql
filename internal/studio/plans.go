package studio

import (
	"context"
	"errors"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/plans"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// ExplainQuery is one console statement to explain; Measure runs it, read-only, for real numbers.
type ExplainQuery struct {
	SQL     string
	Measure bool
}

// PlanResult is the plan, its tables named, and the one thing worth saying about it.
type PlanResult struct {
	db.Plan
	Advice     *plans.Advice `json:"advice,omitempty"`
	CanMeasure bool          `json:"canMeasure"`
}

// Explain asks the database how it runs q. Nothing is changed: measuring is for reads only and
// runs read-only all the same.
func (s *Service) Explain(ctx context.Context, q ExplainQuery) (PlanResult, error) {
	conn, err := s.conn()
	if err != nil {
		return PlanResult{}, err
	}
	stmts := sqlscan.Split(q.SQL, conn.Impl.Syntax())
	switch {
	case len(stmts) == 0:
		return PlanResult{}, invalid(errors.New("write a statement to explain"))
	case len(stmts) > 1:
		return PlanResult{}, invalid(errors.New("explain one statement at a time: select it first"))
	case stmts[0].Starts("EXPLAIN") || stmts[0].Starts("ANALYZE"):
		return PlanResult{}, invalid(errors.New("this is already an EXPLAIN; Explain takes the statement itself"))
	}
	d := conn.Impl.Editing()
	if q.Measure && stmts[0].Write {
		return PlanResult{}, invalid(errors.New("only statements that read can be measured, since measuring runs them; Explain shows the plan without running it"))
	}
	schemaName, err := s.schemas.console(ctx, conn)
	if err != nil {
		return PlanResult{}, err
	}
	schema, err := s.schemas.get(ctx, conn, false)
	if err != nil {
		return PlanResult{}, err
	}
	qctx, cancel := s.bounded(ctx)
	defer cancel()
	plan, err := conn.Impl.Explain(qctx, stmts[0], db.ExplainOptions{Measure: q.Measure, Schema: schemaName})
	if err != nil {
		return PlanResult{}, s.classify(qctx, err, invalid)
	}
	plans.Resolve(&plan, q.SQL, schema)
	var read []db.Table
	each(plan.Steps, func(st db.PlanStep) {
		if t, ok := schema.Table(st.Table); ok && !containsTable(read, t.Name) {
			read = append(read, t)
		}
	})
	counts := map[string]db.RowCount{}
	if len(read) > 0 { // sizes help the advice; without them it says less
		counts, _ = conn.Impl.RowCounts(qctx, read)
	}
	advice := plans.Advise(plans.Input{Plan: plan, SQL: q.SQL, Schema: schema, Counts: counts, Quoter: conn.Impl, Statistics: d.Plans.Statistics})
	return PlanResult{Plan: plan, Advice: advice, CanMeasure: d.Plans.Measure}, nil
}

func each(steps []db.PlanStep, visit func(db.PlanStep)) {
	for _, st := range steps {
		visit(st)
		each(st.Children, visit)
	}
}

func containsTable(ts []db.Table, name string) bool {
	for _, t := range ts {
		if t.Name == name {
			return true
		}
	}
	return false
}
