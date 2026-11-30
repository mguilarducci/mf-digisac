package cli

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// errorLine is the decoded error line main prints on stderr.
type errorLine struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Hint    string `json:"hint"`
	} `json:"error"`
}

// failure runs args like run, requires the command to fail with nothing on
// stdout or stderr, and returns the error line main would print, decoded,
// with the exit code main would use.
func failure(t *testing.T, env map[string]string, args ...string) (errorLine, int) {
	t.Helper()
	stdout, stderr, err := run(t, env, "", args...)
	if err == nil {
		t.Fatalf("%v succeeded, want an error", args)
	}
	if stdout != "" || stderr != "" {
		t.Errorf("stdout = %q, stderr = %q, want both empty on failure", stdout, stderr)
	}
	e := AsError(err)
	line := e.JSON()
	if strings.Contains(line, "\n") {
		t.Errorf("error line %q spans more than one line", line)
	}
	var got errorLine
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("decode error line %q: %v", line, err)
	}
	var keys map[string]map[string]any
	if err := json.Unmarshal([]byte(line), &keys); err != nil {
		t.Fatalf("decode error line %q: %v", line, err)
	}
	if got, want := slices.Sorted(maps.Keys(keys["error"])), []string{"code", "hint", "message"}; !reflect.DeepEqual(got, want) {
		t.Errorf("error keys = %v, want %v", got, want)
	}
	return got, e.ExitCode()
}

func TestNotAuthenticatedExits4WithAHintToLogIn(t *testing.T) {
	got, exit := failure(t, nil, "auth", "status")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
	if !strings.Contains(got.Error.Hint, "digisac auth login") {
		t.Errorf("hint = %q, want it to suggest `digisac auth login`", got.Error.Hint)
	}
	if got.Error.Message == "" {
		t.Error("message is empty")
	}
}

func TestCobraUsageErrorsExit2(t *testing.T) {
	cases := map[string][]string{
		"unknown flag":             {"version", "--nope"},
		"unknown command":          {"nope"},
		"unexpected argument":      {"version", "extra"},
		"unknown auth subcommand":  {"auth", "nope"},
		"bad flag value":           {"version", "--json=maybe"},
		"removed output flag":      {"version", "-o", "json"},
		"removed long output flag": {"auth", "status", "--output", "json"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, args...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
			}
			if got.Error.Message == "" {
				t.Error("message is empty")
			}
		})
	}
}
