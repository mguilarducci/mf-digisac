package digisac_test

import (
	"encoding/json"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

func TestOptIsSetOnlyForAValueOfItsType(t *testing.T) {
	var v struct {
		Present  digisac.Opt[int]            `json:"present"`
		Null     digisac.Opt[int]            `json:"null"`
		Mismatch digisac.Opt[int]            `json:"mismatch"`
		Object   digisac.Opt[map[string]int] `json:"object"`
		Absent   digisac.Opt[int]            `json:"absent"`
	}
	if err := json.Unmarshal([]byte(`{"present":3,"null":null,"mismatch":"3","object":[1]}`), &v); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got, ok := v.Present.Get(); !ok || got != 3 {
		t.Errorf("present = %v, %v; want 3, true", got, ok)
	}
	for name, o := range map[string]digisac.Opt[int]{"null": v.Null, "mismatch": v.Mismatch, "absent": v.Absent} {
		if o.Ptr() != nil {
			t.Errorf("%s is set, want unset", name)
		}
	}
	if v.Object.Ptr() != nil {
		t.Errorf("object is set from an array, want unset")
	}
}

func TestScalarReadsAStringOrANumberAsText(t *testing.T) {
	var v struct {
		Num  digisac.Opt[digisac.Scalar] `json:"num"`
		Str  digisac.Opt[digisac.Scalar] `json:"str"`
		Bool digisac.Opt[digisac.Scalar] `json:"bool"`
	}
	if err := json.Unmarshal([]byte(`{"num":3,"str":"3","bool":true}`), &v); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if v.Num.Value() != "3" || v.Str.Value() != "3" {
		t.Errorf("num, str = %q, %q; want 3, 3", v.Num.Value(), v.Str.Value())
	}
	if v.Bool.Ptr() != nil {
		t.Errorf("bool = %q, want unset", v.Bool.Value())
	}
}

// Malformed tells a value of the wrong JSON type from an absent key or a
// null, which are both only unset.
func TestOptIsMalformedOnlyForAValueOfTheWrongType(t *testing.T) {
	var v struct {
		Present  digisac.Opt[bool] `json:"present"`
		Null     digisac.Opt[bool] `json:"null"`
		Mismatch digisac.Opt[bool] `json:"mismatch"`
		Absent   digisac.Opt[bool] `json:"absent"`
	}
	if err := json.Unmarshal([]byte(`{"present":true,"null":null,"mismatch":"yes"}`), &v); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	for name, tc := range map[string]struct {
		o    digisac.Opt[bool]
		want bool
	}{"present": {v.Present, false}, "null": {v.Null, false}, "mismatch": {v.Mismatch, true}, "absent": {v.Absent, false}} {
		if got := tc.o.Malformed(); got != tc.want {
			t.Errorf("%s.Malformed() = %v, want %v", name, got, tc.want)
		}
	}
}
