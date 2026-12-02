package export

import (
	"slices"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func TestViewOrder(t *testing.T) {
	views := []db.View{
		{Name: "y", Definition: "SELECT * FROM x"},
		{Name: "b", Definition: "SELECT 1 AS b FROM b_v"}, // naming itself is no dependency
		{Name: "a_w", Definition: "SELECT * FROM b"},
		{Name: "a_v", Definition: `SELECT id FROM "B_V"`},
		{Name: "x", Definition: "SELECT * FROM y"}, // a cycle keeps name order
		{Name: "b_v", Definition: "SELECT id FROM t"},
	}
	var got []string
	for _, v := range viewOrder(views) {
		got = append(got, v.Name)
	}
	if want := []string{"b_v", "a_v", "b", "a_w", "x", "y"}; !slices.Equal(got, want) {
		t.Fatalf("viewOrder = %v, want %v", got, want)
	}
}
