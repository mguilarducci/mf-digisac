package enum_test

import (
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/enum"
)

type color string

const red color = "red"

var colors = map[string]color{"RED": red, "1": red}

func TestFromWireMapsAKnownRawValue(t *testing.T) {
	if got := enum.FromWire("RED", colors); got != red {
		t.Errorf("FromWire(RED) = %q, want %q", got, red)
	}
}

func TestFromWireMapsANumericCode(t *testing.T) {
	if got := enum.FromWire("1", colors); got != red {
		t.Errorf("FromWire(1) = %q, want %q", got, red)
	}
}

func TestFromWirePrintsAnUnknownValueInline(t *testing.T) {
	for raw, want := range map[string]color{
		"chatgpt": "unknown{chatgpt}",
		"7":       "unknown{7}",
		"a\"b{c}": "unknown{a\"b{c}}",
	} {
		if got := enum.FromWire(raw, colors); got != want {
			t.Errorf("FromWire(%q) = %q, want %q", raw, got, want)
		}
	}
}

// FromWirePtr is FromWire for an optional value: nil when get has none.
func TestFromWirePtrConvertsAPresentValueAndLeavesAnAbsentOneNil(t *testing.T) {
	present := func() (string, bool) { return "RED", true }
	unknown := func() (string, bool) { return "blue", true }
	absent := func() (string, bool) { return "", false }
	if got := enum.FromWirePtr(present, colors); got == nil || *got != red {
		t.Errorf("FromWirePtr(RED) = %v, want %q", got, red)
	}
	if got := enum.FromWirePtr(unknown, colors); got == nil || *got != "unknown{blue}" {
		t.Errorf("FromWirePtr(blue) = %v, want unknown{blue}", got)
	}
	if got := enum.FromWirePtr(absent, colors); got != nil {
		t.Errorf("FromWirePtr(absent) = %q, want nil", *got)
	}
}
