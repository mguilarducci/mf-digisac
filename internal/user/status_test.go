package user_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/user"
)

// TestEveryStatusFieldIsInTheFieldList fails when a field of Status is not
// printed by any entry of the field list: it sets one model field at a time
// and checks that some entry's value changes.
func TestEveryStatusFieldIsInTheFieldList(t *testing.T) {
	render := func(s user.Status) []string {
		var out []string
		for _, f := range user.StatusFields() {
			b, err := json.Marshal(f.Value(s))
			if err != nil {
				t.Fatalf("marshal %s: %v", f.Name, err)
			}
			out = append(out, string(b))
		}
		return out
	}
	set := map[string]func(*user.Status){
		"URL":   func(s *user.Status) { s.URL = "u" },
		"User":  func(s *user.Status) { s.User.ID = "u1" },
		"Token": func(s *user.Status) { s.Token = "t" },
	}
	zero := render(user.Status{})
	typ := reflect.TypeFor[user.Status]()
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		fill, ok := set[name]
		if !ok {
			t.Errorf("Status.%s has no setter in this test; add one and an entry to StatusFields", name)
			continue
		}
		var s user.Status
		fill(&s)
		if slices.Equal(render(s), zero) {
			t.Errorf("Status.%s is in no entry of user.StatusFields()", name)
		}
	}
}
