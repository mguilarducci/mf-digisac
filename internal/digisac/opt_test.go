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

// time.Time.MarshalJSON refuses a year past 9999, so a timestamp that
// reaches it in UTC is unset rather than a render failure.
func TestTimePastTheJSONYearRangeIsUnset(t *testing.T) {
	var got struct {
		At digisac.Time `json:"at"`
	}
	if err := json.Unmarshal([]byte(`{"at":"9999-12-31T23:00:00-05:00"}`), &got); err != nil {
		t.Fatal(err)
	}
	if v, ok := got.At.Get(); ok {
		t.Errorf("At = %v, want unset", v)
	}
}
