package digisac_test

import (
	"encoding/json"
	"testing"
	"time"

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

// MalformedText keeps the JSON text of a value of the wrong type, so an
// enum can print it as unknown{<raw>}; any other Opt has none.
func TestOptKeepsTheTextOfAValueOfTheWrongType(t *testing.T) {
	var v struct {
		Number  digisac.Opt[string] `json:"number"`
		Object  digisac.Opt[string] `json:"object"`
		Present digisac.Opt[string] `json:"present"`
		Null    digisac.Opt[string] `json:"null"`
		Absent  digisac.Opt[string] `json:"absent"`
	}
	if err := json.Unmarshal([]byte(`{"number": 7 ,"object":{"a": 1},"present":"chat","null":null}`), &v); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got, ok := v.Number.MalformedText(); !ok || got != "7" {
		t.Errorf("number = %q, %v; want 7, true", got, ok)
	}
	if got, ok := v.Object.MalformedText(); !ok || got != `{"a": 1}` {
		t.Errorf("object = %q, %v; want {\"a\": 1}, true", got, ok)
	}
	for name, o := range map[string]digisac.Opt[string]{"present": v.Present, "null": v.Null, "absent": v.Absent} {
		if got, ok := o.MalformedText(); ok {
			t.Errorf("%s = %q, true; want no text", name, got)
		}
	}
}

// Time is a lenient timestamp: an RFC 3339 string is set, in UTC; an absent
// key, a null, a value of the wrong JSON type or an unparsable string is
// unset, so one odd timestamp never fails its object.
func TestTimeDecodesLeniently(t *testing.T) {
	want := time.Date(2026, 11, 20, 13, 0, 0, 500_000_000, time.UTC)
	for name, tc := range map[string]struct {
		json string
		want *time.Time
	}{
		"RFC 3339 with an offset": {`{"at":"2026-11-20T10:00:00.500-03:00"}`, &want},
		"RFC 3339 in UTC":         {`{"at":"2026-11-20T13:00:00.5Z"}`, &want},
		"absent":                  {`{}`, nil},
		"null":                    {`{"at":null}`, nil},
		"wrong JSON type":         {`{"at":7}`, nil},
		"unparsable":              {`{"at":"yesterday"}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			var v struct {
				At digisac.Time `json:"at"`
			}
			if err := json.Unmarshal([]byte(tc.json), &v); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			got := v.At.Ptr()
			if (got == nil) != (tc.want == nil) || (got != nil && (!got.Equal(*tc.want) || got.Location() != time.UTC)) {
				t.Errorf("Ptr() = %v, want %v", got, tc.want)
			}
		})
	}
}

// IsFalse is true for a flag set to false or left out, as the API leaves a
// false flag out; null and malformed are not false, as SQL's column = false
// keeps no NULL.
func TestIsFalseWhenSetToFalseOrAbsent(t *testing.T) {
	var v struct {
		False     digisac.Opt[bool] `json:"false"`
		True      digisac.Opt[bool] `json:"true"`
		Null      digisac.Opt[bool] `json:"null"`
		Malformed digisac.Opt[bool] `json:"malformed"`
		Absent    digisac.Opt[bool] `json:"absent"`
	}
	if err := json.Unmarshal([]byte(`{"false":false,"true":true,"null":null,"malformed":"no"}`), &v); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		o    digisac.Opt[bool]
		want bool
	}{"false": {v.False, true}, "true": {v.True, false}, "null": {v.Null, false}, "malformed": {v.Malformed, false}, "absent": {v.Absent, true}} {
		if got := digisac.IsFalse(tc.o); got != tc.want {
			t.Errorf("%s: IsFalse = %v, want %v", name, got, tc.want)
		}
	}
}
