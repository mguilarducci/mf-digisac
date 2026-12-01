package activity_test

import (
	"slices"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// TestEveryCommentFieldIsInTheFieldList fails when a field of the Comment
// model (its Base) is not printed by any entry of the field list.
func TestEveryCommentFieldIsInTheFieldList(t *testing.T) {
	testutil.EveryFieldPrinted(t, func(c activity.Comment) []any {
		var out []any
		for _, f := range activity.CommentFields() {
			out = append(out, f.Value(c))
		}
		return out
	})
}

func TestCommentFieldNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range activity.CommentFields() {
		if seen[f.Name] {
			t.Errorf("field %q is listed twice", f.Name)
		}
		seen[f.Name] = true
	}
}

func TestTheCommentsViewsAreTheSpecsLists(t *testing.T) {
	var concise, all []string
	for _, f := range activity.CommentFields() {
		all = append(all, f.Name)
		if f.Concise {
			concise = append(concise, f.Name)
		}
	}
	wantConcise := []string{"id", "timestamp", "contact", "ticket", "author", "text"}
	wantAll := append(slices.Clone(wantConcise), "created_at", "updated_at", "service", "ticket_user", "ticket_department", "deleted_at")
	if !slices.Equal(concise, wantConcise) {
		t.Errorf("concise fields = %v, want %v", concise, wantConcise)
	}
	if !slices.Equal(all, wantAll) {
		t.Errorf("detailed fields = %v, want %v", all, wantAll)
	}
}

// TestEveryEventFieldIsInTheFieldList fails when a field of the Event model
// (its Base or its own) is not printed by any entry of the field list.
func TestEveryEventFieldIsInTheFieldList(t *testing.T) {
	testutil.EveryFieldPrinted(t, func(m activity.Event) []any {
		var out []any
		for _, f := range activity.EventFields() {
			out = append(out, f.Value(m))
		}
		return out
	})
}

func TestEventFieldNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range activity.EventFields() {
		if seen[f.Name] {
			t.Errorf("field %q is listed twice", f.Name)
		}
		seen[f.Name] = true
	}
}

func TestTheEventsViewsAreTheSpecsLists(t *testing.T) {
	var concise, all []string
	for _, f := range activity.EventFields() {
		all = append(all, f.Name)
		if f.Concise {
			concise = append(concise, f.Name)
		}
	}
	wantConcise := []string{"id", "timestamp", "contact", "ticket", "author", "text", "type", "assignment"}
	wantAll := append(slices.Clone(wantConcise), "created_at", "updated_at", "service", "ticket_user", "ticket_department", "deleted_at")
	if !slices.Equal(concise, wantConcise) {
		t.Errorf("concise fields = %v, want %v", concise, wantConcise)
	}
	if !slices.Equal(all, wantAll) {
		t.Errorf("detailed fields = %v, want %v", all, wantAll)
	}
}
