package rowdiff_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/rowdiff"
)

// rows is a table as a driver hands it back: bytes, times and decoded JSON.
type rows []map[string]any

func (r rows) FetchRows(_ context.Context, req db.RowsRequest) ([]string, []map[string]any, error) {
	if req.Offset > 0 || req.After != nil {
		return nil, nil, nil
	}
	return nil, r, nil
}
func (r rows) CountRows(context.Context, db.RowsRequest) (int64, error) { return int64(len(r)), nil }

func TestDriverValuesCompareByWhatTheyHold(t *testing.T) {
	at := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	schema := &db.Schema{Tables: []db.Table{{Name: "t", Fields: []db.Field{{Name: "id", IsPrimaryKey: true}, {Name: "raw"}, {Name: "at"}, {Name: "doc"}}}}}
	here := rows{
		{"id": int64(1), "raw": []byte{1}, "at": at, "doc": map[string]any{"a": 1.0, "b": []any{"x"}}},
		{"id": int64(2), "raw": []byte{1}, "at": at.In(time.FixedZone("EAT", 3*3600)), "doc": map[string]any{"b": []any{"x"}, "a": 1.0}},
		{"id": int64(3), "raw": []byte{1}, "at": at, "doc": map[string]any{"a": 1.0}},
		{"id": int64(4), "raw": []byte{1}, "at": at.Add(time.Millisecond), "doc": nil},
	}
	there := rows{
		{"id": int64(1), "raw": []byte{2}, "at": at, "doc": map[string]any{"a": 1.0, "b": []any{"x"}}},
		{"id": int64(2), "raw": []byte{1}, "at": at, "doc": map[string]any{"a": 1.0, "b": []any{"x"}}},
		{"id": int64(3), "raw": []byte{1}, "at": at, "doc": map[string]any{"a": 2.0}},
		{"id": int64(4), "raw": []byte{1}, "at": at, "doc": nil},
	}
	got, err := rowdiff.Compare(context.Background(), rowdiff.Side{Rows: here, Schema: schema}, rowdiff.Side{Rows: there, Schema: schema}, rowdiff.Options{Read: 10, Listed: 10})
	if err != nil {
		t.Fatal(err)
	}
	var differs []string
	for _, c := range got[0].Changed {
		differs = append(differs, fmt.Sprint(c.Here[0], c.Differs))
	}
	// Row 2 is the same instant in another zone and the same JSON in another order.
	if fmt.Sprint(differs) != "[1 [raw] 3 [doc] 4 [at]]" {
		t.Errorf("changed %v", differs)
	}
}
