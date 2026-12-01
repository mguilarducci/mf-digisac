package paging_test

import (
	"errors"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/paging"
)

func TestLimitCoercesTheRequestedPageSize(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 15}, {1, 1}, {15, 15}, {50, 50}, {51, 50}, {1000, 50},
	} {
		got, err := paging.Limit(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("Limit(%d) = %d, %v; want %d, nil", tc.in, got, err, tc.want)
		}
	}
}

func TestLimitRejectsANegativeValue(t *testing.T) {
	if _, err := paging.Limit(-1); !errors.Is(err, paging.ErrInvalidLimit) {
		t.Errorf("Limit(-1) error = %v, want ErrInvalidLimit", err)
	}
}
