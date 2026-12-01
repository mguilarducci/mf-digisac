package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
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
	if !strings.Contains(got.Error.Hint, "`mf-digisac auth login`") {
		t.Errorf("hint = %q, want it to suggest `mf-digisac auth login`", got.Error.Hint)
	}
	if got.Error.Message == "" {
		t.Error("message is empty")
	}
}

// Every command that reads the API reads the credentials first: without
// them it exits 4, after its flags are checked.
func TestEveryAPICommandWithoutCredentialsExits4(t *testing.T) {
	for _, args := range [][]string{
		{"auth", "status"},
		{"contacts", "list"},
		{"contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001"},
		{"comments", "list", "--contact", listContact},
		{"comments", "get", "7f8c2b1e-0000-4000-8000-000000000004"},
		{"events", "list", "--ticket", listTicket},
		{"events", "get", "7f8c2b1e-0000-4000-8000-000000006531"},
		{"messages", "list", "--contact", listContact},
		{"messages", "get", "7f8c2b1e-0000-4000-8000-000000006d31"},
		{"messages", "download", "7f8c2b1e-0000-4000-8000-000000006d31", "--dir", t.TempDir()},
		{"timeline", "list", "--contact", listContact},
	} {
		t.Run(strings.Join(args[:2], " "), func(t *testing.T) {
			got, exit := failure(t, nil, args...)
			if got.Error.Code != "not_authenticated" || exit != 4 {
				t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
			}
		})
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

func TestRejectedTokenExits1WithAHintToLogIn(t *testing.T) {
	srv := fakeDigisac(t)
	env := envCredentials(srv)
	env["DIGISAC_TOKEN"] = "tok_wrong"

	got, exit := failure(t, env, "auth", "status")
	if got.Error.Code != "token_rejected" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want token_rejected, 1", got.Error.Code, exit)
	}
	if !strings.Contains(got.Error.Hint, "`mf-digisac auth login`") {
		t.Errorf("hint = %q, want it to suggest `mf-digisac auth login`", got.Error.Hint)
	}
}

func TestAPIErrorStatusExits1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	env := map[string]string{"DIGISAC_URL": srv.URL, "DIGISAC_TOKEN": testutil.FakeToken}

	got, exit := failure(t, env, "auth", "status")
	if got.Error.Code != "api_error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want api_error, 1", got.Error.Code, exit)
	}
	if !strings.Contains(got.Error.Message, "500") {
		t.Errorf("message = %q, want it to name the status", got.Error.Message)
	}
}

// An error carries its context once: the message of a failed list names
// the list a single time, then what failed.
func TestAListErrorNamesItsListOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	env := map[string]string{"DIGISAC_URL": srv.URL, "DIGISAC_TOKEN": testutil.FakeToken}
	for prefix, args := range map[string][]string{
		"list contacts: ": {"contacts", "list"},
		"get contact 7f8c2b1e-0000-4000-8000-000000000001: ": {"contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001"},
		"list comments: ": {"comments", "list", "--contact", listContact},
		"list events: ":   {"events", "list", "--contact", listContact},
		"list messages: ": {"messages", "list", "--contact", listContact},
		"list timeline: ": {"timeline", "list", "--contact", listContact},
	} {
		t.Run(prefix, func(t *testing.T) {
			got, _ := failure(t, env, args...)
			if !strings.HasPrefix(got.Error.Message, prefix) || strings.Count(got.Error.Message, prefix) != 1 {
				t.Errorf("message = %q, want it to start with %q once", got.Error.Message, prefix)
			}
		})
	}
}

func TestNetworkFailureExits1(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	env := map[string]string{"DIGISAC_URL": url, "DIGISAC_TOKEN": testutil.FakeToken}

	got, exit := failure(t, env, "auth", "status")
	if got.Error.Code != "network_error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want network_error, 1", got.Error.Code, exit)
	}
}

func TestNotFoundExits1(t *testing.T) {
	srv := fakeDigisac(t)
	env := map[string]string{"DIGISAC_URL": srv.URL + "/elsewhere", "DIGISAC_TOKEN": testutil.FakeToken}

	got, exit := failure(t, env, "auth", "status")
	if got.Error.Code != "not_found" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want not_found, 1", got.Error.Code, exit)
	}
}

func TestUnexpectedResponseExits1(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{mePath: {"": `{"name":"no id"}`}})

	got, exit := failure(t, envCredentials(srv), "auth", "status")
	if got.Error.Code != "unexpected_response" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want unexpected_response, 1", got.Error.Code, exit)
	}
}

func TestFailureWithoutACodeOfItsOwnExits1(t *testing.T) {
	env, path := savedConfig(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, exit := failure(t, env, "auth", "status")
	if got.Error.Code != "error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want error, 1", got.Error.Code, exit)
	}
}

func TestInvalidLoginIsAUsageError(t *testing.T) {
	stdout, stderr, err := run(t, nil, "\n", "auth", "login", "--url", "https://acme.digisac.io")
	if err == nil {
		t.Fatal("auth login without a token succeeded, want an error")
	}
	if stdout != "" || stderr != "" {
		t.Errorf("stdout = %q, stderr = %q, want both empty", stdout, stderr)
	}
	if e := AsError(err); e.Code != CodeUsage || e.ExitCode() != 2 {
		t.Errorf("code = %q, exit = %d, want usage_error, 2", e.Code, e.ExitCode())
	}
}

func TestAnAbsentHintPrintsNull(t *testing.T) {
	srv := fakeDigisac(t)
	env := map[string]string{"DIGISAC_URL": srv.URL + "/elsewhere", "DIGISAC_TOKEN": testutil.FakeToken}
	_, _, err := run(t, env, "", "auth", "status")
	if err == nil {
		t.Fatal("auth status succeeded, want not_found")
	}

	line := AsError(err).JSON()
	var got map[string]map[string]any
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("decode error line %q: %v", line, err)
	}
	hint, ok := got["error"]["hint"]
	if !ok || hint != nil {
		t.Errorf("error line = %s, want \"hint\": null", line)
	}
}

func TestRuntimeFailureOfACommandAddedLateIsNotAUsageError(t *testing.T) {
	isolate(t, nil)
	root := NewRootCmd()
	root.AddCommand(&cobra.Command{
		Use:  "late",
		RunE: func(*cobra.Command, []string) error { return errors.New("boom") },
	})
	root.SetArgs([]string{"late"})
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)

	err := root.Execute()
	if e := AsError(err); e.Code != CodeError || e.ExitCode() != 1 {
		t.Errorf("code = %q, exit = %d, want error, 1", e.Code, e.ExitCode())
	}
}

func TestAnUnknownCommandWithHelpIsAUsageError(t *testing.T) {
	got, exit := failure(t, nil, "vershun", "--help")
	if got.Error.Code != "usage_error" || exit != 2 {
		t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
	}
	if !strings.Contains(got.Error.Message, `unknown command "vershun"`) {
		t.Errorf("message = %q, want it to name the unknown command", got.Error.Message)
	}
}

func TestCompletionArgumentErrorsAreUsageErrors(t *testing.T) {
	got, exit := failure(t, nil, "completion", "bash", "extra")
	if got.Error.Code != "usage_error" || exit != 2 {
		t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
	}
}

func TestTooManyArgumentsIsAUsageErrorOnEveryCommand(t *testing.T) {
	for _, path := range append(commandPaths(NewRootCmd(), nil), []string{}) {
		t.Run(strings.Join(path, " "), func(t *testing.T) {
			got, exit := failure(t, nil, append(path, "x1", "x2", "x3", "x4", "x5")...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
			}
		})
	}
}

// The domain words its usage errors without CLI flags; the cli names the
// flag the user typed, after the context of the call, and keeps the
// domain's detail.
func TestDomainUsageErrorsAreReportedWithTheirFlags(t *testing.T) {
	for name, tc := range map[string]struct {
		args   []string
		want   []string
		domain string
	}{
		"malformed token": {[]string{"contacts", "list", "--page-token", "garbage!"}, []string{"invalid --page-token: not a token this CLI made"}, "invalid page token"},
		"another filter": {
			[]string{"contacts", "list", "--type", "self", "--page-token", token(`{"page":2,"per_page":null,"since":null,"until":null,"filters":{"type":"group"}}`)},
			[]string{"--page-token belongs to another query", "repeat that call's flags"}, "does not match this query",
		},
		"another limit": {
			[]string{"contacts", "list", "--limit", "20", "--page-token", token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{}}`)},
			[]string{"--page-token belongs to another query: it was made with --limit 15, and this call has --limit 20", "repeat that call's flags"}, "does not match this query",
		},
		// The domain words a window error without flags; the cli names the
		// flag the user typed.
		"bad since":         {[]string{"comments", "list", "--contact", listContact, "--since", "yesterday"}, []string{`invalid time window: --since "yesterday" is not a duration (30m, 24h, 7d), an RFC 3339 time or a date (2026-11-01)`}, "invalid --since"},
		"bad until":         {[]string{"comments", "list", "--contact", listContact, "--until", "soon"}, []string{`invalid time window: --until "soon" is not a duration (30m, 24h, 7d), an RFC 3339 time or a date (2026-11-01)`}, "invalid --until"},
		"since after until": {[]string{"comments", "list", "--contact", listContact, "--since", "2026-11-03", "--until", "2026-11-01"}, []string{"invalid time window: --since 2026-11-03T00:00:00Z is not before --until 2026-11-01T00:00:00Z"}, "invalid --since"},
		"neither scope":     {[]string{"comments", "list"}, []string{"exactly one of --contact or --ticket is required"}, "invalid scope"},
		"both scopes": {
			[]string{"events", "list", "--contact", listContact, "--ticket", listTicket},
			[]string{"--contact and --ticket cannot be used together; pass exactly one"}, "invalid scope",
		},
		"an empty scope": {[]string{"timeline", "list", "--ticket="}, []string{"--ticket must not be empty"}, "invalid scope"},
		"unknown type":   {[]string{"contacts", "list", "--type", "person"}, []string{`invalid --type "person"; valid types: individual, group, broadcast, self`}, "invalid contact type"},
		"unknown author": {
			[]string{"messages", "list", "--contact", listContact, "--author", "digisac"},
			[]string{`invalid --author "digisac"; valid authors: contact, user, bot`}, "invalid author filter",
		},
		"activity token of other filters": {
			[]string{"comments", "list", "--contact", listContact, "--page-token", token(`{"page":2,"per_page":null,"since":null,"until":null,"filters":{}}`)},
			[]string{"--page-token belongs to another query: it was made with other filters", "repeat that call's flags"}, "does not match this query",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, tc.args...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
			}
			for _, w := range tc.want {
				if !strings.Contains(got.Error.Message, w) {
					t.Errorf("message = %q, want it to contain %q", got.Error.Message, w)
				}
			}
			if strings.Contains(got.Error.Message, tc.domain) {
				t.Errorf("message = %q, want no %q", got.Error.Message, tc.domain)
			}
			// The context of the call comes first, once.
			ctx := "list " + tc.args[0] + ": resolve list: "
			if tc.args[0] == "contacts" {
				ctx = "list contacts: resolve contacts list: "
			}
			if !strings.HasPrefix(got.Error.Message, ctx) || strings.Count(got.Error.Message, ctx) != 1 {
				t.Errorf("message = %q, want it to start with %q once", got.Error.Message, ctx)
			}
		})
	}
}

// The cli words each usage error of internal/ from its typed fields, with
// the flag the user typed, after the context that wraps it.
func TestEveryUsageErrorIsWordedFromItsFields(t *testing.T) {
	since := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		err  error
		want string
	}{
		"malformed token": {
			&paging.InputError{Input: paging.InputPageToken, Err: paging.ErrInvalidToken, Reason: "not a token this CLI made"},
			"invalid --page-token: not a token this CLI made",
		},
		"other filters": {
			&paging.InputError{Input: paging.InputPageToken, Err: paging.ErrTokenMismatch, Reason: "it was made with other filters"},
			"--page-token belongs to another query: it was made with other filters; repeat that call's flags",
		},
		"another limit": {
			&paging.LimitMismatchError{Token: new(15), Query: new(20)},
			"--page-token belongs to another query: it was made with --limit 15, and this call has --limit 20; repeat that call's flags",
		},
		"a dropped limit": {
			&paging.LimitMismatchError{Token: new(15)},
			"--page-token belongs to another query: it was made with --limit 15, and this call has no --limit; repeat that call's flags",
		},
		"an added limit": {
			&paging.LimitMismatchError{Query: new(20)},
			"--page-token belongs to another query: it was made with no --limit, and this call has --limit 20; repeat that call's flags",
		},
		"bad since": {
			&paging.BoundError{Bound: paging.BoundSince, Value: "yesterday"},
			`invalid time window: --since "yesterday" is not ` + paging.BoundFormats,
		},
		"since after until": {
			&paging.OrderError{Since: since, Until: until},
			"invalid time window: --since 2026-11-03T00:00:00Z is not before --until 2026-11-01T00:00:00Z",
		},
		"neither scope": {&activity.ScopeError{}, "exactly one of --contact or --ticket is required"},
		"both scopes": {
			&activity.ScopeError{Given: []activity.Scope{activity.ScopeContact, activity.ScopeTicket}},
			"--contact and --ticket cannot be used together; pass exactly one",
		},
		"an empty contact": {&activity.ScopeError{Given: []activity.Scope{activity.ScopeContact}}, "--contact must not be empty"},
		"an empty ticket":  {&activity.ScopeError{Given: []activity.Scope{activity.ScopeTicket}}, "--ticket must not be empty"},
		"unknown type":     {&contact.TypeError{Value: "person"}, `invalid --type "person"; valid types: individual, group, broadcast, self`},
		"empty type":       {&contact.TypeError{}, `invalid --type ""; valid types: individual, group, broadcast, self`},
		"unknown author":   {&activity.AuthorError{Value: "digisac"}, `invalid --author "digisac"; valid authors: contact, user, bot`},
	} {
		t.Run(name, func(t *testing.T) {
			for _, wrap := range []string{"", "list comments: resolve list: "} {
				err := tc.err
				if wrap != "" {
					err = fmt.Errorf("list comments: %w", fmt.Errorf("resolve list: %w", tc.err))
				}
				e := AsError(err)
				if e.Code != CodeUsage || e.ExitCode() != 2 || e.Hint != usageHint() {
					t.Errorf("AsError = %+v, want usage_error, exit 2, the usage hint", e)
				}
				if e.Message != wrap+tc.want {
					t.Errorf("message = %q, want %q", e.Message, wrap+tc.want)
				}
			}
		})
	}
	login := fmt.Errorf("read login: %w", fmt.Errorf("%w: the URL is required", auth.ErrInvalidLogin))
	if e := AsError(login); e.Code != CodeUsage || e.Message != "read login: invalid login: the URL is required" {
		t.Errorf("invalid login = %+v, want usage_error with its own words", e)
	}
}

// Every usage sentinel of internal/ is in the one table that makes it a
// usage error.
func TestEveryUsageSentinelIsAUsageError(t *testing.T) {
	for _, sentinel := range []error{
		auth.ErrInvalidLogin, paging.ErrInvalidToken, paging.ErrTokenMismatch, paging.ErrInvalidWindow,
		activity.ErrInvalidScope, contact.ErrInvalidType, activity.ErrInvalidAuthor,
	} {
		if e := AsError(fmt.Errorf("x: %w", sentinel)); e.Code != CodeUsage {
			t.Errorf("%v: code = %q, want usage_error", sentinel, e.Code)
		}
	}
}

// Hints name the command as it runs: mf-digisac on its own, mf digisac as
// an mf plugin (MF_PLUGIN_NAME).
func TestHintsNameTheCommandAsItRuns(t *testing.T) {
	for root, env := range map[string]map[string]string{
		"mf-digisac": nil,
		"mf digisac": {"MF_PLUGIN_NAME": "digisac"},
	} {
		t.Run(root, func(t *testing.T) {
			got, _ := failure(t, env, "auth", "status")
			if want := "Run `" + root + " auth login`"; !strings.HasPrefix(got.Error.Hint, want) {
				t.Errorf("login hint = %q, want it to start with %q", got.Error.Hint, want)
			}
			got, _ = failure(t, env, "contacts", "list", "--page-token", "garbage!")
			if want := "Run `" + root + " --help` for usage."; got.Error.Hint != want {
				t.Errorf("usage hint = %q, want %q", got.Error.Hint, want)
			}
		})
	}
}

// Every example runs the shipped executable, mf-digisac, in --help too.
func TestHelpExamplesRunMfDigisac(t *testing.T) {
	stdout, _, err := run(t, nil, "", "contacts", "list", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "  mf-digisac contacts list --type individual") || strings.Contains(stdout, "  digisac ") {
		t.Errorf("contacts list --help examples do not run mf-digisac:\n%s", stdout)
	}
	if !strings.Contains(stdout, "mf-digisac contacts list [flags]") {
		t.Errorf("contacts list --help usage does not name mf-digisac:\n%s", stdout)
	}
}
