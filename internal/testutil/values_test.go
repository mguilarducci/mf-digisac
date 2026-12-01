package testutil_test

import (
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

func TestValueHelpers(t *testing.T) {
	if p := testutil.Ptr(3); *p != 3 {
		t.Errorf("Ptr(3) = %d", *p)
	}
	if got := testutil.At("2026-11-20T10:00:00-03:00"); !got.Equal(time.Date(2026, 11, 20, 13, 0, 0, 0, time.UTC)) {
		t.Errorf("At = %v, want 13:00 UTC", got)
	}
	if got := testutil.Dump(map[string]int{"a": 1}); got != "{\n  \"a\": 1\n}" {
		t.Errorf("Dump = %q", got)
	}
}
