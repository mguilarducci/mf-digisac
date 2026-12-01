package schema_test

import (
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/schema"
)

func TestConciseAndDetailedSetTheView(t *testing.T) {
	value := func(s string) any { return s }
	if f := schema.Concise("id", value); f.Name != "id" || !f.Concise || f.Value("x") != "x" {
		t.Errorf("Concise = %+v, want id in the Concise view", f)
	}
	if f := schema.Detailed("note", value); f.Name != "note" || f.Concise || f.Value("y") != "y" {
		t.Errorf("Detailed = %+v, want note outside the Concise view", f)
	}
}

func TestRefToIsNilWithoutAnID(t *testing.T) {
	if r := schema.RefTo("s1", true); r == nil || *r != (schema.Ref{ID: "s1"}) {
		t.Errorf("RefTo(s1) = %+v, want {s1, null}", r)
	}
	if r := schema.RefTo("", false); r != nil {
		t.Errorf("RefTo(none) = %+v, want nil", r)
	}
	if r := schema.MessageRefTo("m1", true); r == nil || r.ID != "m1" {
		t.Errorf("MessageRefTo(m1) = %+v, want {m1}", r)
	}
	if r := schema.MessageRefTo("", false); r != nil {
		t.Errorf("MessageRefTo(none) = %+v, want nil", r)
	}
}
