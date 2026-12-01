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
