package user_test

import (
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
	"github.com/mguilarducci/mf-digisac/internal/user"
)

// TestEveryStatusFieldIsInTheFieldList fails when a field of Status is not
// printed by any entry of the field list.
func TestEveryStatusFieldIsInTheFieldList(t *testing.T) {
	testutil.EveryFieldPrinted(t, func(s user.Status) []any {
		var out []any
		for _, f := range user.StatusFields() {
			out = append(out, f.Value(s))
		}
		return out
	})
}
