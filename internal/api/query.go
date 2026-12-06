package api

import (
	"net/http"
)

type queryRequest struct {
	SQL       string `json:"sql"`
	Confirmed bool   `json:"confirmed"`
}

type queryResponse struct {
	Columns              []string `json:"columns"`
	ColumnTypes          []string `json:"columnTypes"`
	Rows                 [][]any  `json:"rows"`
	RowsAffected         int64    `json:"rowsAffected"`
	IsWrite              bool     `json:"isWrite"`
	Truncated            bool     `json:"truncated"`
	Statements           int      `json:"statements"`
	RequiresConfirmation bool     `json:"requiresConfirmation"`
	// More is the last statement's further result sets, after the one above; usually empty.
	More []resultSet `json:"more"`
}

type resultSet struct {
	Columns     []string `json:"columns"`
	ColumnTypes []string `json:"columnTypes"`
	Rows        [][]any  `json:"rows"`
	Truncated   bool     `json:"truncated"`
}

func (h *handler) handleQuery(w http.ResponseWriter, r *http.Request) {
	var req queryRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	res, err := h.studio.Query(r.Context(), req.SQL, req.Confirmed)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	// Never null: the console reads columns and rows on every result.
	if res.Columns == nil {
		res.Columns = []string{}
	}
	if res.ColumnTypes == nil {
		res.ColumnTypes = []string{}
	}
	if res.Rows == nil {
		res.Rows = [][]any{}
	}
	more := make([]resultSet, len(res.More))
	for i, m := range res.More {
		more[i] = resultSet{Columns: m.Columns, ColumnTypes: m.ColumnTypes, Rows: m.Rows, Truncated: m.Truncated}
	}
	writeJSON(w, http.StatusOK, queryResponse{
		Columns:              res.Columns,
		ColumnTypes:          res.ColumnTypes,
		Rows:                 res.Rows,
		RowsAffected:         res.RowsAffected,
		IsWrite:              res.IsWrite,
		Truncated:            res.Truncated,
		Statements:           res.Statements,
		RequiresConfirmation: res.RequiresConfirmation,
		More:                 more,
	})
}
