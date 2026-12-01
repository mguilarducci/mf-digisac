package testutil

import (
	"encoding/json"
	"time"
)

// Ptr is a pointer to a copy of v, for a model field a test expects.
func Ptr[T any](v T) *T { return &v }

// At is the RFC 3339 time s, for a timestamp a test expects. It panics on
// a malformed s, a mistake in the test itself.
func At(s string) *time.Time {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return &v
}

// Dump is v as indented JSON, to show a model in a test's failure.
func Dump(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err.Error()
	}
	return string(b)
}
