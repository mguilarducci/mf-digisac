// Package paging holds the pagination contract every list shares (ADR 0003):
// the page size, the Page token and the Page a list returns. It
// imports no package of ours: each domain package fills a token's filters in
// its own canonical form.
package paging

import (
	"errors"
	"fmt"
	"time"
)

// The page sizes a list may ask for.
const (
	// DefaultLimit is the page size when none is asked for (0), the Digisac
	// server's documented default.
	DefaultLimit = 15
	// MaxLimit is the largest page size; a larger one is coerced to it.
	MaxLimit = 50
)

// The usage errors of paging.
var (
	// ErrInvalidLimit is a negative page size.
	ErrInvalidLimit = errors.New("invalid limit")
)

// Input is a list input a usage error can be about, in domain words.
type Input string

// The inputs of a list.
const (
	InputLimit     Input = "limit"
	InputPageToken Input = "page token"
)

// InputError is a list input that can't be used: which Input, the usage
// sentinel it is (Err), and why, in words that name no CLI flag (Reason),
// so the CLI can word it with the flag the user typed.
type InputError struct {
	Input  Input
	Err    error
	Reason string
}

func (e *InputError) Error() string { return e.Err.Error() + ": " + e.Reason }
func (e *InputError) Unwrap() error { return e.Err }

// Limit is the page size a request for n gives: 0 is DefaultLimit, more than
// MaxLimit is MaxLimit, and a negative n is ErrInvalidLimit, as an
// *InputError.
func Limit(n int) (int, error) {
	switch {
	case n < 0:
		return 0, &InputError{Input: InputLimit, Err: ErrInvalidLimit,
			Reason: fmt.Sprintf("%d is negative; use 1 to %d, or 0 for %d", n, MaxLimit, DefaultLimit)}
	case n == 0:
		return DefaultLimit, nil
	case n > MaxLimit:
		return MaxLimit, nil
	default:
		return n, nil
	}
}

// Page is one page of a list: its items in the API's order, the token of
// the next page ("" on the last one), and the Time window the list used
// (nil for a list without one, such as contacts list).
type Page[T any] struct {
	Items []T
	Next  string
	Since *time.Time
	Until *time.Time
}

// PageOf is the page tok fetched: data, each item converted by convert, in
// order, with tok's Time window and, when a page follows (HasNext, by the
// API's lastPage when hasLast), the token of the next one. An item convert
// fails on fails the page.
func PageOf[W, T any](tok Token, data []W, lastPage int, hasLast bool, convert func(W) (T, error)) (Page[T], error) {
	page := Page[T]{Items: make([]T, 0, len(data)), Since: tok.Since, Until: tok.Until}
	for _, w := range data {
		v, err := convert(w)
		if err != nil {
			return Page[T]{}, err
		}
		page.Items = append(page.Items, v)
	}
	if tok.HasNext(len(data), lastPage, hasLast) {
		page.Next = tok.Next().String()
	}
	return page, nil
}
