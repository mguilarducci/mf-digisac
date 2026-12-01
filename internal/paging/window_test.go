package paging_test

import (
	"errors"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/paging"
)

var now = time.Date(2026, 11, 30, 15, 4, 5, 0, time.UTC)

func TestWindowAcceptsADurationAnRFC3339TimeOrABareDate(t *testing.T) {
	for name, tc := range map[string]struct {
		since, until         string
		wantSince, wantUntil time.Time
	}{
		"the defaults":       {"", "", now.Add(-24 * time.Hour), now},
		"hours and minutes":  {"1h30m", "30m", now.Add(-90 * time.Minute), now.Add(-30 * time.Minute)},
		"days":               {"7d", "1d", now.AddDate(0, 0, -7), now.AddDate(0, 0, -1)},
		"RFC 3339, in UTC":   {"2026-11-01T09:00:00-03:00", "2026-11-02T12:00:00Z", time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC), time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)},
		"bare date midnight": {"2026-11-01", "2026-11-03", time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)},
	} {
		t.Run(name, func(t *testing.T) {
			since, until, err := paging.Window(tc.since, tc.until, now)
			if err != nil {
				t.Fatalf("Window(%q, %q): %v", tc.since, tc.until, err)
			}
			if !since.Equal(tc.wantSince) || since.Location() != time.UTC {
				t.Errorf("since = %v, want %v in UTC", since, tc.wantSince)
			}
			if !until.Equal(tc.wantUntil) || until.Location() != time.UTC {
				t.Errorf("until = %v, want %v in UTC", until, tc.wantUntil)
			}
		})
	}
}

func TestWindowRejectsWhatItCannotRead(t *testing.T) {
	for name, tc := range map[string]struct{ since, until string }{
		"garbage since":         {"yesterday", ""},
		"garbage until":         {"", "soon"},
		"negative duration":     {"-1h", ""},
		"negative days":         {"-2d", ""},
		"impossible date":       {"2026-02-30", ""},
		"since after until":     {"2026-11-03", "2026-11-01"},
		"since equal to until":  {"2026-11-01", "2026-11-01"},
		"a fraction of days":    {"1.5d", ""},
		"a day count overflows": {"99999999999999999d", ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := paging.Window(tc.since, tc.until, now)
			if !errors.Is(err, paging.ErrInvalidWindow) {
				t.Errorf("Window(%q, %q) = %v, want ErrInvalidWindow", tc.since, tc.until, err)
			}
		})
	}
}
