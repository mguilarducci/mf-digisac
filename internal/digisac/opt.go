package digisac

import (
	"bytes"
	"encoding/json"
	"time"
)

// Opt is an optional API value, decoded leniently: an absent key, a JSON
// null and a value of the wrong JSON type all leave it unset, so one odd
// value never fails the object that holds it. Required keys are checked by
// the domain, which reads them through Opt too.
type Opt[T any] struct {
	v    T
	set  bool
	null bool
	bad  bool
	// raw is the JSON text of a value of the wrong type, kept so an enum
	// can print it as unknown{<raw>}.
	raw string
}

// UnmarshalJSON sets o when b decodes as a T, and leaves it unset otherwise.
func (o *Opt[T]) UnmarshalJSON(b []byte) error {
	*o = Opt[T]{}
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.null = true
		return nil
	}
	var v T
	if ok := json.Unmarshal(b, &v) == nil; ok {
		*o = Opt[T]{v: v, set: true}
	} else {
		*o = Opt[T]{bad: true, raw: string(bytes.TrimSpace(b))} // drops what decoded before the mismatch
	}
	return nil
}

// Malformed reports whether the key held a value of the wrong JSON type.
// An absent key and a null are unset but not malformed.
func (o Opt[T]) Malformed() bool { return o.bad }

// MalformedText returns the JSON text of a value of the wrong JSON type, as
// the API sent it, and whether the key held one.
func (o Opt[T]) MalformedText() (string, bool) { return o.raw, o.bad }

// IsFalse reports whether the flag o is false as the API's where compares
// it: set to false, or absent, since the API leaves a false flag out. An
// explicit null is SQL's NULL, which column = false never keeps, and a
// malformed value is not false either.
func IsFalse(o Opt[bool]) bool {
	v, ok := o.Get()
	return ok && !v || o.absent()
}

// absent reports whether the key was left out: unset, and neither null nor
// malformed.
func (o Opt[T]) absent() bool { return !o.set && !o.null && !o.bad }

// Get returns the value and whether it is set.
func (o Opt[T]) Get() (T, bool) { return o.v, o.set }

// Value returns the value, or T's zero value when it is unset.
func (o Opt[T]) Value() T { return o.v }

// Ptr returns a pointer to a copy of the value, or nil when it is unset.
func (o Opt[T]) Ptr() *T {
	if !o.set {
		return nil
	}
	v := o.v
	return &v
}

// Time is an optional API timestamp, decoded leniently like Opt: an absent
// key, a null, a value of the wrong JSON type or a string that is not RFC
// 3339 leaves it unset. A set Time is in UTC. Every domain reads timestamps
// through it, so "an unusable timestamp is null" is one rule.
type Time struct {
	Opt[time.Time]
}

// UnmarshalJSON sets t when b is an RFC 3339 string, and leaves it unset
// otherwise.
func (t *Time) UnmarshalJSON(b []byte) error {
	var s Opt[string]
	if err := s.UnmarshalJSON(b); err != nil {
		return err
	}
	*t = Time{}
	raw, ok := s.Get()
	if !ok {
		t.Opt = Opt[time.Time]{null: s.null, bad: s.bad, raw: s.raw}
		return nil
	}
	if v, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		t.Opt = Opt[time.Time]{v: v.UTC(), set: true}
		return nil
	}
	// Not RFC 3339: unset, like a value of the wrong JSON type.
	t.Opt = Opt[time.Time]{bad: true, raw: string(bytes.TrimSpace(b))}
	return nil
}
