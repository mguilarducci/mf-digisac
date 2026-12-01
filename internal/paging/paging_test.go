package paging_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/paging"
)

func TestLimitCoercesTheRequestedPageSize(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 15}, {1, 1}, {15, 15}, {50, 50}, {51, 50}, {1000, 50},
	} {
		got, err := paging.Limit(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("Limit(%d) = %d, %v; want %d, nil", tc.in, got, err, tc.want)
		}
	}
}

func TestLimitRejectsANegativeValue(t *testing.T) {
	_, err := paging.Limit(-1)
	if !errors.Is(err, paging.ErrInvalidLimit) {
		t.Errorf("Limit(-1) error = %v, want ErrInvalidLimit", err)
	}
	noFlag(t, err)
}

// noFlag fails t when err's message names a CLI flag: paging never sees
// the CLI, so its messages are in domain words.
func noFlag(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "--") {
		t.Errorf("error = %q, want a domain message that names no flag", err)
	}
}
