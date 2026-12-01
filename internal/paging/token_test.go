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
	return paging.Query{PerPage: 15, Filters: map[string]string{"type": "group", "search": "maria"}}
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
	first, err := paging.Resume("", q)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := paging.Resume(first.Next().String(), q)
	if err != nil {
		t.Fatal(err)
	}
	if tok.Page != 2 || !reflect.DeepEqual(tok.Query, q) {
		t.Errorf("resumed = %+v, want page 2 of %+v", tok, q)
	}
}

// The token is the base64url of {page, per_page, since, until, filters}.
func TestATokenIsTheBase64urlOfItsJSON(t *testing.T) {
	tok, _ := paging.Resume("", paging.Query{PerPage: 15})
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
		"not base64":     "%%%",
		"not JSON":       enc([]byte("nope")),
		"page 0":         enc([]byte(`{"page":0,"per_page":15,"since":null,"until":null,"filters":{}}`)),
		"no per_page":    enc([]byte(`{"page":2,"since":null,"until":null,"filters":{}}`)),
		"per_page > max": enc([]byte(`{"page":2,"per_page":51,"since":null,"until":null,"filters":{}}`)),
	} {
		if _, err := paging.Resume(token, paging.Query{PerPage: 15}); !errors.Is(err, paging.ErrInvalidToken) {
			t.Errorf("%s: error = %v, want ErrInvalidToken", name, err)
		}
	}
}

func TestResumeRejectsATokenOfAnotherQuery(t *testing.T) {
	first, _ := paging.Resume("", query())
	token := first.Next().String()
	for name, change := range map[string]func(*paging.Query){
		"another limit":     func(q *paging.Query) { q.PerPage = 50 },
		"another filter":    func(q *paging.Query) { q.Filters["type"] = "self" },
		"an added filter":   func(q *paging.Query) { q.Filters["service"] = "s1" },
		"a removed filter":  func(q *paging.Query) { delete(q.Filters, "search") },
		"no filters at all": func(q *paging.Query) { q.Filters = nil },
	} {
		q := query()
		change(&q)
		if _, err := paging.Resume(token, q); !errors.Is(err, paging.ErrTokenMismatch) {
			t.Errorf("%s: error = %v, want ErrTokenMismatch", name, err)
		}
	}
}

func TestNoFiltersMatchesAnEmptyFilterSet(t *testing.T) {
	first, _ := paging.Resume("", paging.Query{PerPage: 15})
	if _, err := paging.Resume(first.Next().String(), paging.Query{PerPage: 15, Filters: map[string]string{}}); err != nil {
		t.Errorf("error = %v, want nil", err)
	}
}
