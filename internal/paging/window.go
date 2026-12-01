package paging

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DefaultSince is the since bound when it is absent: the last 24 hours. An
// absent until bound is now.
const DefaultSince = "24h"

// ErrInvalidWindow is a Time window bound that can't be read (a
// *BoundError), or a since that is not before until (an *OrderError).
var ErrInvalidWindow = errors.New("invalid time window")

// Bound is one end of a Time window.
type Bound string

// The ends of a Time window.
const (
	BoundSince Bound = "since"
	BoundUntil Bound = "until"
)

// BoundFormats is what a Time window bound may be.
const BoundFormats = "a duration (30m, 24h, 7d), an RFC 3339 time or a date (2026-11-01)"

// BoundError is a Time window bound that can't be read. It is
// ErrInvalidWindow.
type BoundError struct {
	Bound Bound
	Value string
}

func (e *BoundError) Error() string {
	return fmt.Sprintf("%s: %s %q is not %s", ErrInvalidWindow, e.Bound, e.Value, BoundFormats)
}

func (e *BoundError) Unwrap() error { return ErrInvalidWindow }

// OrderError is a Time window whose since is not before its until. It is
// ErrInvalidWindow.
type OrderError struct {
	Since time.Time
	Until time.Time
}

func (e *OrderError) Error() string {
	return fmt.Sprintf("%s: since %s is not before until %s", ErrInvalidWindow, e.Since.Format(time.RFC3339), e.Until.Format(time.RFC3339))
}

func (e *OrderError) Unwrap() error { return ErrInvalidWindow }

// Window resolves the since and until bounds to the absolute Time window they ask
// for, in UTC, at the instant now. Each takes a duration before now (30m,
// 24h, 7d), an RFC 3339 time, or a bare date (2026-11-01, midnight UTC). An
// empty since is DefaultSince and an empty until is now. since must come
// before until.
func Window(since, until string, now time.Time) (time.Time, time.Time, error) {
	if since == "" {
		since = DefaultSince
	}
	s, err := instant(BoundSince, since, now)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	u := now.UTC()
	if until != "" {
		if u, err = instant(BoundUntil, until, now); err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	if !s.Before(u) {
		return time.Time{}, time.Time{}, &OrderError{Since: s, Until: u}
	}
	return s, u, nil
}

// instant is the UTC time the value v of bound names at the instant now. A
// time outside the years 0 to 9999 in UTC can't be printed as RFC 3339 (ADR
// 0003): it is a BoundError too.
func instant(bound Bound, v string, now time.Time) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
		if y := t.UTC().Year(); y < 0 || y > 9999 {
			return time.Time{}, &BoundError{Bound: bound, Value: v}
		}
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.DateOnly, v); err == nil {
		return t, nil
	}
	if d, ok := duration(v); ok {
		return now.Add(-d).UTC(), nil
	}
	return time.Time{}, &BoundError{Bound: bound, Value: v}
}

// duration reads a non-negative Go duration, or a whole number of days
// such as 7d.
func duration(v string) (time.Duration, bool) {
	if days, ok := strings.CutSuffix(v, "d"); ok {
		n, err := strconv.ParseInt(days, 10, 64)
		if err != nil || n < 0 || n > int64(time.Duration(1<<63-1)/(24*time.Hour)) {
			return 0, false
		}
		return time.Duration(n) * 24 * time.Hour, true
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, false
	}
	return d, true
}

// CheckWindowFlags reports whether the since and until bounds can be read, without
// resolving them: on a later page the window is the page token's, frozen
// when the first page resolved it, so the flags are only checked for a
// usage error and matched against the token as typed.
func CheckWindowFlags(since, until string) error {
	if since != "" {
		if _, err := instant(BoundSince, since, time.Time{}); err != nil {
			return err
		}
	}
	if until != "" {
		if _, err := instant(BoundUntil, until, time.Time{}); err != nil {
			return err
		}
	}
	return nil
}
