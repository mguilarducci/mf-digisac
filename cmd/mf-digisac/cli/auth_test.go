package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
	"github.com/mguilarducci/mf-digisac/internal/user"
)

func TestAuthStatusJSON(t *testing.T) {
	srv := fakeDigisac(t)

	stdout, _, err := run(t, envCredentials(srv), "", "auth", "status")
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	want := map[string]any{
		"url":   srv.URL,
		"user":  map[string]any{"id": "u1", "name": "Ada Lovelace", "email": "ada@example.com"},
		"token": "tok_************mnop",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAuthStatusPrintsItsFieldsInTheFieldListsOrder(t *testing.T) {
	srv := fakeDigisac(t)

	stdout, _, err := run(t, envCredentials(srv), "", "auth", "status")
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	var want []string
	for _, f := range user.StatusFields() {
		want = append(want, f.Name)
	}
	if got := topLevelKeys(t, stdout); !slices.Equal(got, want) {
		t.Errorf("top-level keys = %v, want %v", got, want)
	}
}

func TestAuthStatusNeverPrintsTheRawObject(t *testing.T) {
	for _, args := range [][]string{{"auth", "status"}, {"auth", "status", "--json"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			srv := fakeDigisac(t)

			stdout, stderr, err := run(t, envCredentials(srv), "", args...)
			if err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			for _, leak := range []string{
				"accountId", "acc_should_not_print", "isSuperAdmin", "x_should_not_print",
				"password", "pw_should_not_print", "accessToken", "secret_should_not_print", testutil.FakeToken,
			} {
				if strings.Contains(stdout+stderr, leak) {
					t.Errorf("output contains %q:\nstdout=%s\nstderr=%s", leak, stdout, stderr)
				}
			}
		})
	}
}

func TestDebugAPITracesToStderrWithTheTokenMasked(t *testing.T) {
	srv := fakeDigisac(t)
	env := envCredentials(srv)
	env["DIGISAC_DEBUG"] = "api"

	stdout, stderr, err := run(t, env, "", "auth", "status")
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	for _, want := range []string{"GET " + srv.URL + mePath, "Authorization: Bearer ***", meBody} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	if strings.Contains(stderr, testutil.FakeToken) {
		t.Errorf("stderr = %q, want the token masked", stderr)
	}
	if strings.Contains(stdout, "acc_should_not_print") {
		t.Errorf("stdout = %q, want the trace only on stderr", stdout)
	}
}

func TestWithoutDebugNothingExtraIsWritten(t *testing.T) {
	srv := fakeDigisac(t)

	_, stderr, err := run(t, envCredentials(srv), "", "auth", "status")
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestDebugTracesTheLoginCheck(t *testing.T) {
	srv := fakeDigisac(t)

	_, stderr, err := run(t, map[string]string{"DIGISAC_DEBUG": "api"}, testutil.FakeToken+"\n", "auth", "login", "--url", srv.URL+"/api/v1")
	if err != nil {
		t.Fatalf("auth login: %v", err)
	}
	if !strings.Contains(stderr, "Authorization: Bearer ***") || strings.Contains(stderr, testutil.FakeToken) {
		t.Errorf("stderr = %q, want a trace with the token masked", stderr)
	}
}

// configPath returns the config file location under the XDG config dir
// configHome. Pass os.Getenv("XDG_CONFIG_HOME") for the dir run set up.
func configPath(configHome string) string {
	return filepath.Join(configHome, "digisac", "config.json")
}

func TestAuthLoginSavesVerifiedToken(t *testing.T) {
	srv := fakeDigisac(t)

	stdout, stderr, err := run(t, nil, testutil.FakeToken+"\n", "auth", "login", "--url", srv.URL+"/api/v1")
	if err != nil {
		t.Fatalf("auth login: %v", err)
	}
	path := configPath(os.Getenv("XDG_CONFIG_HOME"))
	var printed map[string]any
	if err := json.Unmarshal([]byte(stdout), &printed); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	if want := map[string]any{"url": srv.URL, "config_path": path}; !reflect.DeepEqual(printed, want) {
		t.Errorf("stdout = %v, want %v", printed, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode config %q: %v", raw, err)
	}
	want := map[string]string{"url": srv.URL, "token": testutil.FakeToken}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("config = %v, want %v", got, want)
	}
}

// A piped login reads the URL without a prompt, so a failure leaves stderr
// to main's one JSON error line.
func TestAuthLoginReadsAPipedURLWithoutAPrompt(t *testing.T) {
	srv := fakeDigisac(t)

	stdout, stderr, err := run(t, nil, srv.URL+"/api/v1\n"+testutil.FakeToken+"\n", "auth", "login")
	if err != nil {
		t.Fatalf("auth login: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want no prompt for piped input", stderr)
	}
	if !json.Valid([]byte(stdout)) {
		t.Errorf("stdout = %q, want JSON", stdout)
	}

	_, stderr, err = run(t, nil, srv.URL+"/api/v1\ntok_wrong\n", "auth", "login")
	if err == nil {
		t.Fatal("auth login with a rejected token succeeded, want error")
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want nothing before the error line", stderr)
	}
}

func TestAuthLoginRejectedTokenSavesNothing(t *testing.T) {
	srv := fakeDigisac(t)

	_, _, err := run(t, nil, "tok_wrong\n", "auth", "login", "--url", srv.URL+"/api/v1")
	if err == nil {
		t.Fatal("auth login with a rejected token succeeded, want error")
	}
	if _, statErr := os.Stat(configPath(os.Getenv("XDG_CONFIG_HOME"))); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("config file exists after rejected login (stat err = %v), want none", statErr)
	}
}

// savedConfig writes a config file into a fresh XDG config dir and returns the
// env that points run at it, plus the file's path.
func savedConfig(t *testing.T) (env map[string]string, path string) {
	t.Helper()
	dir := t.TempDir()
	path = configPath(dir)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	raw := `{"url":"https://acme.digisac.io","token":"` + testutil.FakeToken + `"}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"XDG_CONFIG_HOME": dir}, path
}

// runLogout runs auth logout with env, requires an empty stderr, and
// returns what it printed, decoded.
func runLogout(t *testing.T, env map[string]string) map[string]any {
	t.Helper()
	stdout, stderr, err := run(t, env, "", "auth", "logout")
	if err != nil {
		t.Fatalf("auth logout: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	return got
}

func TestAuthLogoutRemovesSavedConfig(t *testing.T) {
	env, path := savedConfig(t)

	got := runLogout(t, env)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("config file still exists after logout (stat err = %v)", err)
	}
	if want := map[string]any{"logged_out": true, "token_in_env": false}; !reflect.DeepEqual(got, want) {
		t.Errorf("stdout = %v, want %v", got, want)
	}
}

func TestAuthLogoutNotesTokenStillInEnv(t *testing.T) {
	env, path := savedConfig(t)
	env["DIGISAC_TOKEN"] = testutil.FakeToken

	got := runLogout(t, env)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("config file still exists after logout (stat err = %v)", err)
	}
	if want := map[string]any{"logged_out": true, "token_in_env": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("stdout = %v, want %v", got, want)
	}
}

// auth status names its step once, whichever part of reading the current
// User fails.
func TestAuthStatusErrorsNameTheTokenCheck(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{mePath: {"": `{"name":"Ada"}`}})
	got, _ := failure(t, envCredentials(srv), "auth", "status")
	if want := "check token: unexpected response: current user has no id"; got.Error.Message != want {
		t.Errorf("message = %q, want %q", got.Error.Message, want)
	}
}

// topLevelKeys is the keys of the JSON object doc, in order, with repeats,
// skipping every nested value.
func topLevelKeys(t *testing.T, doc string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(doc))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("stdout %q is not a JSON object", doc)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("read key of %q: %v", doc, err)
		}
		key, ok := tok.(string)
		if !ok {
			t.Fatalf("key token %v of %q is not a string", tok, doc)
		}
		keys = append(keys, key)
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatalf("read value of %q: %v", doc, err)
		}
	}
	return keys
}
