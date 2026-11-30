package cli

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestVersionPrintsJSON(t *testing.T) {
	stdout, stderr, err := run(t, nil, "", "version")
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	if want := map[string]any{"version": "dev"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}
