package paging_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/paging"
)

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
	_, tokenErr := paging.Resume("%%%", paging.Query{PerPage: new(15)})
	tok := paging.Token{Page: 2, Query: paging.Query{PerPage: new(15), Filters: map[string]string{"type": "group"}}}
	_, filterErr := paging.Resume(tok.String(), paging.Query{PerPage: new(15)})
	for name, tc := range map[string]struct {
		err  error
		want paging.InputError
	}{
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

// PageOf converts what one page fetched, in order, with the token of the
// next page when one follows and the token's Time window.
func TestPageOfConvertsEachItemAndTellsTheNextPage(t *testing.T) {
	since := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	tok := paging.Token{Page: 1, Query: paging.Query{PerPage: new(2), Since: &since, Until: &until}}
	double := func(n int) (int, error) { return 2 * n, nil }

	page, err := paging.PageOf(tok, []int{1, 2}, 0, false, double)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(page.Items, []int{2, 4}) || page.Since != &since || page.Until != &until {
		t.Errorf("page = %+v, want items [2 4] in the token's window", page)
	}
	if page.Next != tok.Next().String() {
		t.Errorf("next = %q, want the token of page 2", page.Next)
	}
	last, err := paging.PageOf(tok, []int{1, 2}, 1, true, double)
	if err != nil || last.Next != "" {
		t.Errorf("on the last page: next = %q, %v; want none", last.Next, err)
	}
	empty, err := paging.PageOf(tok, nil, 0, false, double)
	if err != nil || empty.Items == nil || len(empty.Items) != 0 {
		t.Errorf("no data: items = %#v, %v; want an empty list", empty.Items, err)
	}
}

func TestPageOfFailsOnTheFirstItemItCannotConvert(t *testing.T) {
	boom := errors.New("boom")
	_, err := paging.PageOf(paging.Token{Page: 1, Query: paging.Query{PerPage: new(15)}}, []int{1}, 1, true,
		func(int) (int, error) { return 0, boom })
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}
