package contact_test

import (
	"slices"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// TestEveryModelFieldIsInTheFieldList fails when a field of Contact is not
// printed by any entry of the field list.
func TestEveryModelFieldIsInTheFieldList(t *testing.T) {
	testutil.EveryFieldPrinted(t, func(c contact.Contact) []any {
		var out []any
		for _, f := range contact.GetFields() {
			out = append(out, f.Value(c))
		}
		return out
	})
}

func TestFieldNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, f := range contact.GetFields() {
		if seen[f.Name] {
			t.Errorf("field %q is listed twice", f.Name)
		}
		seen[f.Name] = true
	}
}

func TestTheConciseViewIsTheSpecsList(t *testing.T) {
	var got []string
	for _, f := range contact.Fields() {
		if f.Concise {
			got = append(got, f.Name)
		}
	}
	want := []string{"id", "name", "internal_name", "alternative_name", "type", "phone", "email", "handle",
		"service", "current_ticket", "last_message_at", "last_contact_message_at", "unread", "archived", "visible"}
	if !slices.Equal(got, want) {
		t.Errorf("concise fields = %v, want %v", got, want)
	}
}
