package activity_test

import (
	"slices"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/schema"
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

// TestEveryMessageFieldIsInTheGetFieldList fails when a field of the
// Message model, its Base included, is printed by no entry of the field
// list of messages get; the list's field list is the same minus reactions.
func TestEveryMessageFieldIsInTheGetFieldList(t *testing.T) {
	testutil.EveryFieldPrinted(t, func(m activity.Message) []any {
		var out []any
		for _, f := range activity.MessageGetFields() {
			out = append(out, f.Value(m))
		}
		return out
	})
}

func TestTheMessagesViewsAreTheSpecsLists(t *testing.T) {
	names := func(fs []schema.Field[activity.Message]) (concise, all []string) {
		seen := map[string]bool{}
		for _, f := range fs {
			if seen[f.Name] {
				t.Errorf("field %q is listed twice", f.Name)
			}
			seen[f.Name] = true
			all = append(all, f.Name)
			if f.Concise {
				concise = append(concise, f.Name)
			}
		}
		return concise, all
	}
	wantConcise := []string{
		"id", "timestamp", "contact", "ticket", "author", "text",
		"type", "file", "quoted_message", "reaction_parent_message", "ack", "edited", "revoked", "has_reaction",
		"location", "vcards", "mentions",
	}
	wantAll := append(slices.Clone(wantConcise),
		"created_at", "updated_at", "service", "ticket_user", "ticket_department", "obfuscated", "origin", "deleted_at")
	concise, all := names(activity.MessageFields())
	if !slices.Equal(concise, wantConcise) {
		t.Errorf("list concise fields = %v, want %v", concise, wantConcise)
	}
	if !slices.Equal(all, wantAll) {
		t.Errorf("list detailed fields = %v, want %v", all, wantAll)
	}
	wantGetConcise := append(slices.Clone(wantConcise), "reactions")
	wantGetAll := append(slices.Clone(wantGetConcise), wantAll[len(wantConcise):]...)
	concise, all = names(activity.MessageGetFields())
	if !slices.Equal(concise, wantGetConcise) {
		t.Errorf("get concise fields = %v, want %v", concise, wantGetConcise)
	}
	if !slices.Equal(all, wantGetAll) {
		t.Errorf("get detailed fields = %v, want %v", all, wantGetAll)
	}
}

// TestEveryBaseFieldIsInTheBaseFieldList fails when a field of the Activity
// base is not printed by any entry of BaseFields, the list the Timeline
// prints for an Activity whose kind can't be told.
func TestEveryBaseFieldIsInTheBaseFieldList(t *testing.T) {
	testutil.EveryFieldPrinted(t, func(b activity.Base) []any {
		var out []any
		for _, f := range activity.BaseFields() {
			out = append(out, f.Value(b))
		}
		return out
	})
	var names []string
	for _, f := range activity.BaseFields() {
		names = append(names, f.Name)
	}
	want := []string{"id", "timestamp", "contact", "ticket", "author", "text", "created_at", "updated_at", "service", "ticket_user", "ticket_department", "deleted_at"}
	if !slices.Equal(names, want) {
		t.Errorf("fields = %v, want %v", names, want)
	}
}
