package paging

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"
)

// The usage errors of a Page token.
var (
	// ErrInvalidToken is a Page token this package did not make.
	ErrInvalidToken = errors.New("invalid page token")
	// ErrTokenMismatch is a Page token given with a page size or a filter
	// other than the ones of the call that made it.
	ErrTokenMismatch = errors.New("page token does not match this query")
)

// LimitMismatchError is a page token made with another page size than the
// query's. It is ErrTokenMismatch.
type LimitMismatchError struct {
	Token int
	Query int
}

func (e *LimitMismatchError) Error() string {
	return fmt.Sprintf("%s: it was made with a page size of %d, not %d", ErrTokenMismatch, e.Token, e.Query)
}

func (e *LimitMismatchError) Unwrap() error { return ErrTokenMismatch }

// Query is what a list call asks for, besides its position: the page size
// (from Limit), the Time window (nil for a list without one) and the
// filters, in the canonical form of the domain package that lists.
type Query struct {
	PerPage int
	Since   *time.Time
	Until   *time.Time
	Filters map[string]string
}

// Token is the Page token: one page of a Query. Its text form, String, is
// the base64url of {page, per_page, since, until, filters}.
type Token struct {
	Query

	Page int
}

// tokenJSON is a Token as its text form holds it.
type tokenJSON struct {
	Page    int               `json:"page"`
	PerPage int               `json:"per_page"`
	Since   *time.Time        `json:"since"`
	Until   *time.Time        `json:"until"`
	Filters map[string]string `json:"filters"`
}

// Resume is the page a call fetches: the 1st page of q when token is
// empty, else the page token names. A token this package did not make is
// ErrInvalidToken and one made with other filters ErrTokenMismatch, both as
// an *InputError; one made for another page size is a *LimitMismatchError,
// ErrTokenMismatch too. The Time window is the token's, resolved by the call
// that made it.
func Resume(token string, q Query) (Token, error) {
	if token == "" {
		return Token{Page: 1, Query: q}, nil
	}
	t, err := decode(token)
	if err != nil {
		return Token{}, err
	}
	if t.PerPage != q.PerPage {
		return Token{}, &LimitMismatchError{Token: t.PerPage, Query: q.PerPage}
	}
	if !maps.Equal(t.Filters, q.Filters) {
		return Token{}, &InputError{Input: InputPageToken, Err: ErrTokenMismatch, Reason: "it was made with other filters"}
	}
	return t, nil
}

// Next is the token of the page after t.
func (t Token) Next() Token {
	return Token{Page: t.Page + 1, Query: t.Query}
}

// String is the token in its text form, as a list prints and takes it.
func (t Token) String() string {
	j := tokenJSON{Page: t.Page, PerPage: t.PerPage, Since: t.Since, Until: t.Until, Filters: t.Filters}
	if j.Filters == nil {
		j.Filters = map[string]string{}
	}
	b, _ := json.Marshal(j) //nolint:errcheck,errchkjson // ints, times and strings only: Marshal cannot fail
	return base64.RawURLEncoding.EncodeToString(b)
}

func decode(token string) (Token, error) {
	notOurs := &InputError{Input: InputPageToken, Err: ErrInvalidToken, Reason: "not a token this CLI made"}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return Token{}, notOurs
	}
	var j tokenJSON
	if err := json.Unmarshal(raw, &j); err != nil {
		return Token{}, notOurs
	}
	if j.Page < 1 || j.PerPage < 1 || j.PerPage > MaxLimit {
		return Token{}, notOurs
	}
	return Token{Page: j.Page, Query: Query{PerPage: j.PerPage, Since: j.Since, Until: j.Until, Filters: j.Filters}}, nil
}

// HasNext tells whether a page follows the page t fetched, which held n
// items: by the API's last page number when it sends one (hasLast), else by
// whether the page was full.
func (t Token) HasNext(n, lastPage int, hasLast bool) bool {
	if hasLast {
		return t.Page < lastPage
	}
	return n == t.PerPage
}
