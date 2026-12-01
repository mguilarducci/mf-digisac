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

// A usage error says which input was wrong and why, in typed fields, so the
// CLI words it with its own flag without rewriting the text.
func TestAUsageErrorNamesItsInputAndWhy(t *testing.T) {
	_, limitErr := paging.Limit(-1)
	_, tokenErr := paging.Resume("%%%", paging.Query{PerPage: 15})
	tok := paging.Token{Page: 2, Query: paging.Query{PerPage: 15, Filters: map[string]string{"type": "group"}}}
	_, filterErr := paging.Resume(tok.String(), paging.Query{PerPage: 15})
	for name, tc := range map[string]struct {
		err  error
		want paging.InputError
	}{
		"negative limit":  {limitErr, paging.InputError{Input: paging.InputLimit, Err: paging.ErrInvalidLimit, Reason: "-1 is negative; use 1 to 50, or 0 for 15"}},
		"malformed token": {tokenErr, paging.InputError{Input: paging.InputPageToken, Err: paging.ErrInvalidToken, Reason: "not a token this CLI made"}},
		"other filters":   {filterErr, paging.InputError{Input: paging.InputPageToken, Err: paging.ErrTokenMismatch, Reason: "it was made with other filters"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := errors.AsType[*paging.InputError](tc.err)
			if !ok || *got != tc.want {
				t.Fatalf("error = %#v, want %#v", tc.err, tc.want)
			}
			if !errors.Is(tc.err, tc.want.Err) || tc.err.Error() != tc.want.Err.Error()+": "+tc.want.Reason {
				t.Errorf("error = %q, want %v: %s", tc.err, tc.want.Err, tc.want.Reason)
			}
		})
	}
}
