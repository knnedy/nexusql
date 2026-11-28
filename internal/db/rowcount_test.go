package db_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func TestCountTables(t *testing.T) {
	tables := []db.Table{{Name: "small"}, {Name: "big"}, {Name: "deep"}, {Name: "denied"}, {Name: "stale"}}
	sizes := map[string]int64{"small": 3, "big": 5_000_000, "deep": 101, "stale": 2}
	var counted []string
	count := func(_ context.Context, table db.Table, limit int64) (int64, error) {
		counted = append(counted, table.Name)
		if table.Name == "denied" {
			return 0, errors.New("permission denied")
		}
		return min(sizes[table.Name], limit), nil
	}
	// A low or stale estimate is not trusted: those tables are counted.
	got := db.CountTables(context.Background(), tables, 100, map[string]int64{"big": 4_900_000, "stale": 90}, count)

	want := map[string]db.RowCount{
		"small": {Rows: 3, Kind: db.CountExact},
		"big":   {Rows: 4_900_000, Kind: db.CountEstimate},
		"deep":  {Rows: 100, Kind: db.CountAtLeast},
		"stale": {Rows: 2, Kind: db.CountExact},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if want := []string{"small", "deep", "denied", "stale"}; !reflect.DeepEqual(counted, want) {
		t.Errorf("counted %v, want %v: a large estimate is never scanned", counted, want)
	}
}

func TestCountTablesStopsWhenOutOfTime(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	got := db.CountTables(ctx, []db.Table{{Name: "a"}, {Name: "b"}, {Name: "c"}}, 100, nil,
		func(_ context.Context, table db.Table, _ int64) (int64, error) {
			if table.Name == "b" {
				cancel()
				return 0, context.Canceled
			}
			return 1, nil
		})
	if want := map[string]db.RowCount{"a": {Rows: 1, Kind: db.CountExact}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v: what was gathered so far", got, want)
	}
}
