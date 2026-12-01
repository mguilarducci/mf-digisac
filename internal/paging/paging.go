// Package paging holds the pagination contract every list shares (ADR 0003):
// the page size of --limit, the Page token and the Page a list returns. It
// imports no package of ours: each domain package fills a token's filters in
// its own canonical form.
package paging

import (
	"errors"
	"fmt"
	"time"
)

// The page sizes of --limit.
const (
	// DefaultLimit is the page size when --limit is absent or 0, the Digisac
	// server's documented default.
	DefaultLimit = 15
	// MaxLimit is the largest page size; a larger --limit is coerced to it.
	MaxLimit = 50
)

// The usage errors of paging.
var (
	// ErrInvalidLimit is a negative --limit.
	ErrInvalidLimit = errors.New("invalid --limit")
)

// Limit is the page size --limit n asks for: 0 is DefaultLimit, more than
// MaxLimit is MaxLimit, and a negative n is ErrInvalidLimit.
func Limit(n int) (int, error) {
	switch {
	case n < 0:
		return 0, fmt.Errorf("%w: %d is negative; use 1 to %d, or 0 for %d", ErrInvalidLimit, n, MaxLimit, DefaultLimit)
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
