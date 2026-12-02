package dbtest

import (
	"context"
	"testing"
)

// noteComment is the comment Harness.Comments puts on noted.title; the quote tests escaping.
const noteComment = "Shown on the shelf; it's kept short"

// testComments checks column comments are read: noted.title has noteComment, noted.id none.
func testComments(t *testing.T, h Harness) {
	if len(h.Comments) == 0 {
		t.Skip("the dialect has no column comments")
	}
	p := h.Open(t)
	for _, stmt := range h.Comments {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, ok := sch.Table("noted")
	if !ok {
		t.Fatalf("noted missing from %+v", sch.Tables)
	}
	if f, _ := tbl.Field("title"); f.Comment != noteComment {
		t.Errorf("title.Comment = %q, want %q", f.Comment, noteComment)
	}
	if f, _ := tbl.Field("id"); f.Comment != "" {
		t.Errorf("id.Comment = %q, want none", f.Comment)
	}
}
