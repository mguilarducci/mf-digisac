package paging_test

import (
	"encoding/base64"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/paging"
)

func query() paging.Query {
	return paging.Query{PerPage: new(15), Filters: map[string]string{"type": "group", "search": "maria"}}
}

// first is the token of the 1st page of q.
func first(t *testing.T, q paging.Query) paging.Token {
	t.Helper()
	tok, err := paging.Resume("", q)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestResumeWithoutATokenStartsAtThe1stPage(t *testing.T) {
	tok, err := paging.Resume("", query())
	if err != nil {
		t.Fatal(err)
	}
	if tok.Page != 1 || !reflect.DeepEqual(tok.Query, query()) {
		t.Errorf("Resume(\"\") = %+v, want page 1 of %+v", tok, query())
	}
}

func TestTheNextPageTokenResumesAtTheNextPage(t *testing.T) {
	since := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	q := query()
	q.Since, q.Until = &since, &until
	tok, err := paging.Resume(first(t, q).Next().String(), q)
	if err != nil {
		t.Fatal(err)
	}
	if tok.Page != 2 || !reflect.DeepEqual(tok.Query, q) {
		t.Errorf("resumed = %+v, want page 2 of %+v", tok, q)
	}
}

// The token is the base64url of {page, per_page, since, until, filters}.
func TestATokenIsTheBase64urlOfItsJSON(t *testing.T) {
	tok := first(t, paging.Query{PerPage: new(15)})
	raw, err := base64.RawURLEncoding.DecodeString(tok.Next().String())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"page":2,"per_page":15,"since":null,"until":null,"filters":{}}`
	if string(raw) != want {
		t.Errorf("token = %s, want %s", raw, want)
	}
}

func TestResumeRejectsAMalformedToken(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	for name, token := range map[string]string{
		"not base64": "%%%",
		"not JSON":   enc([]byte("nope")),
		"page 0":     enc([]byte(`{"page":0,"per_page":15,"since":null,"until":null,"filters":{}}`)),
	} {
		_, err := paging.Resume(token, paging.Query{PerPage: new(15)})
		if !errors.Is(err, paging.ErrInvalidToken) {
			t.Errorf("%s: error = %v, want ErrInvalidToken", name, err)
		}
		noFlag(t, err)
	}
}

func TestResumeRejectsATokenOfAnotherQuery(t *testing.T) {
	token := first(t, query()).Next().String()
	for name, change := range map[string]func(*paging.Query){
		"another limit":     func(q *paging.Query) { q.PerPage = new(50) },
		"a dropped limit":   func(q *paging.Query) { q.PerPage = nil },
		"another filter":    func(q *paging.Query) { q.Filters["type"] = "self" },
		"an added filter":   func(q *paging.Query) { q.Filters["service"] = "s1" },
		"a removed filter":  func(q *paging.Query) { delete(q.Filters, "search") },
		"no filters at all": func(q *paging.Query) { q.Filters = nil },
	} {
		q := query()
		change(&q)
		_, err := paging.Resume(token, q)
		if !errors.Is(err, paging.ErrTokenMismatch) {
			t.Errorf("%s: error = %v, want ErrTokenMismatch", name, err)
		}
		noFlag(t, err)
	}
}

// nil is no page size: a token made without one resumes only without one.
func TestATokenWithoutAPageSizeResumesOnlyWithoutOne(t *testing.T) {
	token := first(t, paging.Query{}).Next().String()
	if _, err := paging.Resume(token, paging.Query{}); err != nil {
		t.Errorf("no page size: error = %v, want nil", err)
	}
	_, err := paging.Resume(token, paging.Query{PerPage: new(15)})
	var mismatch *paging.LimitMismatchError
	if !errors.As(err, &mismatch) || mismatch.Token != nil || mismatch.Query == nil || *mismatch.Query != 15 {
		t.Errorf("an added limit: error = %#v, want a LimitMismatchError from none to 15", err)
	}
	noFlag(t, err)
}

func TestNoFiltersMatchesAnEmptyFilterSet(t *testing.T) {
	if _, err := paging.Resume(first(t, paging.Query{PerPage: new(15)}).Next().String(), paging.Query{PerPage: new(15), Filters: map[string]string{}}); err != nil {
		t.Errorf("error = %v, want nil", err)
	}
}

func TestHasNextFollowsTheAPIsLastPageElseANonEmptyPage(t *testing.T) {
	tok := paging.Token{Page: 2, Query: paging.Query{PerPage: new(15)}}
	for name, tc := range map[string]struct {
		n, lastPage int
		hasLast     bool
		want        bool
	}{
		"before the last page":    {15, 3, true, true},
		"on the last page":        {15, 2, true, false},
		"no lastPage, full page":  {15, 0, false, true},
		"no lastPage, short page": {14, 0, false, true},
		"no lastPage, empty page": {0, 0, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := tok.HasNext(tc.n, tc.lastPage, tc.hasLast); got != tc.want {
				t.Errorf("HasNext(%d, %d, %v) = %v, want %v", tc.n, tc.lastPage, tc.hasLast, got, tc.want)
			}
		})
	}
}
