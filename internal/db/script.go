package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"slices"

	"github.com/knnedy/nexusql/internal/sqlscan"
)

// StatementError is a refusal at statement Index (from 0) of a run of Of statements.
type StatementError struct {
	Index, Of int
	Err       error
}

func (e *StatementError) Error() string {
	return fmt.Sprintf("statement %d of %d: %v", e.Index+1, e.Of, e.Err)
}
func (e *StatementError) Unwrap() error { return e.Err }

// InStatement marks err with its statement's position in a multi-statement run.
func InStatement(err error, i, n int) error {
	if n == 1 {
		return err
	}
	return &StatementError{Index: i, Of: n, Err: err}
}

// SQLSession is how a database/sql dialect runs a console session.
type SQLSession struct {
	Pool        *sql.DB
	Scan        func(*sql.Rows, int) (QueryResult, error) // one result set, capped
	ReadOnlyOn  string                                    // makes the session refuse writes
	ReadOnlyOff string                                    // undoes ReadOnlyOn on a kept session
	Reset       string                                    // restores a kept session's settings after any run
	Keep        bool                                      // the connection is the database (in-memory)
	Enter       func(schema string) string                // SQL resolving names in schema for the run
}

// RunScript is ExecuteScript for database/sql drivers.
func RunScript(ctx context.Context, s SQLSession, stmts []sqlscan.Statement, opts ScriptOptions) (res QueryResult, err error) {
	c, err := s.Pool.Conn(ctx)
	if err != nil {
		return QueryResult{}, fmt.Errorf("acquire connection: %w", err)
	}
	defer func() {
		switch {
		case err == nil && !res.Cut() && !opts.ReadOnly && opts.Schema == "" && sqlscan.OnlyReads(stmts):
		case s.Keep: // closing would drop the database; undo the session instead
			bg := context.Background()
			_, _ = c.ExecContext(bg, "ROLLBACK")
			if opts.ReadOnly {
				_, _ = c.ExecContext(bg, s.ReadOnlyOff)
			}
			if s.Reset != "" {
				_, _ = c.ExecContext(bg, s.Reset)
			}
		default: // closing ends any transaction, setting or temp table the run left
			_ = c.Raw(func(any) error { return driver.ErrBadConn })
		}
		_ = c.Close()
	}()

	if opts.ReadOnly {
		if _, err = c.ExecContext(ctx, s.ReadOnlyOn); err != nil {
			return QueryResult{}, fmt.Errorf("enter read-only mode: %w", err)
		}
	}
	if opts.Schema != "" && s.Enter != nil { // the session is closed after the run, so this goes with it
		if _, err = c.ExecContext(ctx, s.Enter(opts.Schema)); err != nil {
			return QueryResult{}, fmt.Errorf("enter %s: %w", opts.Schema, err)
		}
	}
	var affected int64
	for i, st := range stmts {
		if i == len(stmts)-1 && st.Rows {
			res, err = queryCapped(ctx, c, st.Text, opts.MaxRows, s.Scan)
		} else {
			res, err = QueryResult{}, nil
			var r sql.Result
			if r, err = c.ExecContext(ctx, st.Text); err == nil && st.Write {
				res.RowsAffected, err = r.RowsAffected()
			}
		}
		if err != nil {
			return QueryResult{IsWrite: sqlscan.AnyWrite(stmts)}, InStatement(err, i, len(stmts))
		}
		affected += res.RowsAffected
	}
	res.RowsAffected, res.IsWrite = affected, sqlscan.AnyWrite(stmts)
	return res, nil
}

func queryCapped(ctx context.Context, c *sql.Conn, text string, maxRows int,
	scan func(*sql.Rows, int) (QueryResult, error)) (QueryResult, error) {
	qctx, cancel := context.WithCancel(ctx)
	defer cancel()
	rows, err := c.QueryContext(qctx, text)
	if err != nil {
		return QueryResult{}, err
	}
	res, err := scan(rows, maxRows)
	// A cut set ends the reading: the rest of the stream is dropped with the connection.
	for err == nil && !res.Cut() && rows.NextResultSet() {
		var more QueryResult
		if more, err = scan(rows, maxRows); err == nil { // the driver skips CALL's closing status set
			res.More = append(res.More, more)
		}
	}
	if err == nil {
		err = rows.Err()
	}
	if res.Cut() {
		cancel() // before Close: MySQL would otherwise read every remaining row
	}
	rows.Close()
	return res, err
}

// Cut reports whether any result set stopped at the row cap.
func (r QueryResult) Cut() bool {
	return r.Truncated || slices.ContainsFunc(r.More, func(m QueryResult) bool { return m.Truncated })
}
