package paging

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DefaultSince is --since when it is absent: the last 24 hours. An absent
// --until is now.
const DefaultSince = "24h"

// ErrInvalidWindow is a --since or --until the CLI cannot read, or a since
// that is not before until.
var ErrInvalidWindow = errors.New("invalid time window")

// Window resolves --since and --until to the absolute Time window they ask
// for, in UTC, at the instant now. Each takes a duration before now (30m,
// 24h, 7d), an RFC 3339 time, or a bare date (2026-11-01, midnight UTC). An
// empty since is DefaultSince and an empty until is now. since must come
// before until.
func Window(since, until string, now time.Time) (time.Time, time.Time, error) {
	if since == "" {
		since = DefaultSince
	}
	s, err := instant("--since", since, now)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	u := now.UTC()
	if until != "" {
		if u, err = instant("--until", until, now); err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	if !s.Before(u) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: --since %s is not before --until %s",
			ErrInvalidWindow, s.Format(time.RFC3339), u.Format(time.RFC3339))
	}
	return s, u, nil
}

// instant is the UTC time flag's value v names at the instant now.
func instant(flag, v string, now time.Time) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.DateOnly, v); err == nil {
		return t, nil
	}
	if d, ok := duration(v); ok {
		return now.Add(-d).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("%w: %s %q is not a duration (30m, 24h, 7d), an RFC 3339 time or a date (2026-11-01)",
		ErrInvalidWindow, flag, v)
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

// CheckWindowFlags reports whether --since and --until can be read, without
// resolving them: on a later page the window is the page token's, frozen
// when the first page resolved it, so the flags are only checked for a
// usage error and matched against the token as typed.
func CheckWindowFlags(since, until string) error {
	if since != "" {
		if _, err := instant("--since", since, time.Time{}); err != nil {
			return err
		}
	}
	if until != "" {
		if _, err := instant("--until", until, time.Time{}); err != nil {
			return err
		}
	}
	return nil
}
