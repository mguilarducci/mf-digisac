package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

func TestAuthStatusTable(t *testing.T) {
	srv := fakeDigisac(t)

	stdout, _, err := run(t, envCredentials(srv), "", "auth", "status")
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	want := "URL:   " + srv.URL + "\n" +
		"User:  Ada Lovelace <ada@example.com>\n" +
		"Token: tok_************mnop\n"
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestAuthStatusJSON(t *testing.T) {
	srv := fakeDigisac(t)

	stdout, _, err := run(t, envCredentials(srv), "", "auth", "status", "-o", "json")
	if err != nil {
		t.Fatalf("auth status -o json: %v", err)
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

func TestAuthStatusNeverPrintsTheRawObject(t *testing.T) {
	for _, args := range [][]string{{"auth", "status"}, {"auth", "status", "-o", "json"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			srv := fakeDigisac(t)

			stdout, stderr, err := run(t, envCredentials(srv), "", args...)
			if err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			for _, leak := range []string{"accountId", "acc_should_not_print", "isSuperAdmin", "x_should_not_print", testutil.FakeToken} {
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

	stdout, stderr, err := run(t, env, "", "auth", "status", "-o", "json")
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

func TestNotAuthenticated(t *testing.T) {
	cases := [][]string{
		{"auth", "status"},
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, _, err := run(t, nil, "", args...)
			if err == nil || !strings.HasPrefix(err.Error(), "not authenticated") {
				t.Fatalf("err = %v, want not authenticated error", err)
			}
		})
	}
}

// configPath returns the config file location under the XDG config dir
// configHome. Pass os.Getenv("XDG_CONFIG_HOME") for the dir run set up.
func configPath(configHome string) string {
	return filepath.Join(configHome, "digisac", "config.json")
}

func TestAuthLoginSavesVerifiedToken(t *testing.T) {
	srv := fakeDigisac(t)

	_, stderr, err := run(t, nil, testutil.FakeToken+"\n", "auth", "login", "--url", srv.URL+"/api/v1")
	if err != nil {
		t.Fatalf("auth login: %v", err)
	}
	path := configPath(os.Getenv("XDG_CONFIG_HOME"))
	wantLine := "Logged in to " + srv.URL + " (saved to " + path + ")\n"
	if !strings.HasSuffix(stderr, wantLine) {
		t.Errorf("stderr = %q, want it to end with %q", stderr, wantLine)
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

func TestAuthLogoutRemovesSavedConfig(t *testing.T) {
	env, path := savedConfig(t)

	stdout, stderr, err := run(t, env, "", "auth", "logout")
	if err != nil {
		t.Fatalf("auth logout: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("config file still exists after logout (stat err = %v)", err)
	}
	if stderr != "Logged out.\n" {
		t.Errorf("stderr = %q, want %q", stderr, "Logged out.\n")
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
}

func TestAuthLogoutNotesTokenStillInEnv(t *testing.T) {
	env, path := savedConfig(t)
	env["DIGISAC_TOKEN"] = testutil.FakeToken

	_, stderr, err := run(t, env, "", "auth", "logout")
	if err != nil {
		t.Fatalf("auth logout: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("config file still exists after logout (stat err = %v)", err)
	}
	want := "Logged out.\nNote: DIGISAC_TOKEN is still set in your environment.\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}
