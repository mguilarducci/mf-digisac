package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const commentPath = "/api/v1/messages/k1"

// commentBody is the fake API's comment k1. Besides the keys the CLI prints,
// it carries keys that must never reach stdout.
const commentBody = `{
  "id": "k1", "timestamp": "2026-11-20T10:00:00.000-03:00",
  "type": "comment", "isComment": true, "isFromMe": true, "isFromBot": false,
  "text": "Called the customer back",
  "contactId": "c1", "ticketId": "t1", "userId": "u1", "fromId": null,
  "serviceId": "s1", "ticketUserId": "u2", "ticketDepartmentId": "d1",
  "accountId": "acc_should_not_print",
  "data": {"secret": "secret_should_not_print"},
  "createdAt": "2026-11-20T13:00:01.000Z", "updatedAt": "2026-11-20T13:00:02.000Z",
  "deletedAt": "2026-11-21T09:00:00.000-03:00",
  "contact": {"id": "c1", "name": "Maria", "accountId": "acc_should_not_print"},
  "ticket": {"id": "t1", "protocol": "2026112000001"},
  "user": {"id": "u1", "name": "Ada Lovelace", "email": "ada_should_not_print@example.com"}
}`

const commentConcise = `{
  "id": "k1",
  "timestamp": "2026-11-20T13:00:00Z",
  "contact": {
    "id": "c1",
    "name": "Maria"
  },
  "ticket": {
    "id": "t1",
    "protocol": "2026112000001"
  },
  "author": {
    "kind": "user",
    "id": "u1",
    "name": "Ada Lovelace"
  },
  "text": "Called the customer back"
}
`

// commentDetailedTail is what the Detailed view prints after the Concise
// fields. The API does not return the Service, Ticket User or Ticket
// Department names in this call, so they are null. deleted_at is kept, in
// UTC (ADR 0002).
const commentDetailedTail = `  "created_at": "2026-11-20T13:00:01Z",
  "updated_at": "2026-11-20T13:00:02Z",
  "service": {
    "id": "s1",
    "name": null
  },
  "ticket_user": {
    "id": "u2",
    "name": null
  },
  "ticket_department": {
    "id": "d1",
    "name": null
  },
  "deleted_at": "2026-11-21T12:00:00Z"
}
`

func commentServer(t *testing.T, body string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{commentPath: {"": body}})
}

func getCommentCmd(t *testing.T, args ...string) (stdout string, srv *testutil.FakeServer) {
	t.Helper()
	srv = commentServer(t, commentBody)
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"comments", "get", "k1"}, args...)...)
	if err != nil {
		t.Fatalf("comments get %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout, srv
}

func TestCommentsGetPrintsTheConciseView(t *testing.T) {
	stdout, _ := getCommentCmd(t)
	if stdout != commentConcise {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, commentConcise)
	}
}

func TestCommentsGetDetailedPrintsEveryFieldWithUnreturnedLabelsNull(t *testing.T) {
	stdout, srv := getCommentCmd(t, "--detailed")
	want := strings.TrimSuffix(commentConcise, "\n}\n") + ",\n" + commentDetailedTail
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
	if n := len(srv.RequestedQueries(commentPath)); n != 1 {
		t.Errorf("API calls = %d, want 1: never an extra call for a label", n)
	}
}

func TestCommentsGetNeverPrintsTheRawObject(t *testing.T) {
	stdout, _ := getCommentCmd(t, "--detailed")
	for _, leak := range []string{"accountId", "acc_should_not_print", "secret_should_not_print", "ada_should_not_print", "isComment", "userId"} {
		if strings.Contains(stdout, leak) {
			t.Errorf("stdout contains %q", leak)
		}
	}
}

func TestCommentsGetFieldsPrintsThoseFieldsInSchemaOrder(t *testing.T) {
	stdout, _ := getCommentCmd(t, "--fields", "text,ticket_user,id")
	want := `{
  "id": "k1",
  "text": "Called the customer back",
  "ticket_user": {
    "id": "u2",
    "name": null
  }
}
`
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestCommentsGetAsksForTheSpecsIncludes(t *testing.T) {
	_, srv := getCommentCmd(t)
	want := map[string]string{
		"include[0]": "file", "include[1]": "contact", "include[2]": "ticket", "include[3]": "from", "include[4]": "user",
	}
	queries := srv.RequestedQueries(commentPath)
	if len(queries) != 1 || len(queries[0]) != len(want) {
		t.Fatalf("queries = %v, want one with exactly %v", queries, want)
	}
	for k, v := range want {
		if got := queries[0].Get(k); got != v {
			t.Errorf("query %s = %q, want %q", k, got, v)
		}
	}
}

func TestCommentsGetOfAnotherKindOfRecordIsNotFound(t *testing.T) {
	srv := commentServer(t, `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"text":"hi"}`)
	got, exit := failure(t, envCredentials(srv), "comments", "get", "k1")
	if got.Error.Code != "not_found" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want not_found, 1", got.Error.Code, exit)
	}
}

func TestCommentsGetRuntimeErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		body, token, code string
		exit              int
	}{
		"empty 200":      {"", testutil.FakeToken, "not_found", 1},
		"no timestamp":   {`{"id":"k1","isComment":true,"type":"comment"}`, testutil.FakeToken, "unexpected_response", 1},
		"rejected token": {commentBody, "tok_wrong", "token_rejected", 1},
	} {
		t.Run(name, func(t *testing.T) {
			srv := commentServer(t, tc.body)
			env := envCredentials(srv)
			env["DIGISAC_TOKEN"] = tc.token
			got, exit := failure(t, env, "comments", "get", "k1")
			if got.Error.Code != tc.code || exit != tc.exit {
				t.Errorf("code = %q, exit = %d, want %s, %d", got.Error.Code, exit, tc.code, tc.exit)
			}
		})
	}
}

func TestCommentsGetUsageErrors(t *testing.T) {
	srv := commentServer(t, commentBody)
	for name, args := range map[string][]string{
		"no id":               {},
		"two ids":             {"k1", "k2"},
		"unknown field":       {"k1", "--fields", "nope"},
		"fields and detailed": {"k1", "--fields", "id", "--detailed"},
		"a list flag":         {"k1", "--contact", "c1"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, envCredentials(srv), append([]string{"comments", "get"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
	if n := len(srv.RequestedQueries(commentPath)); n != 0 {
		t.Errorf("usage errors made %d API calls, want 0", n)
	}
}

func TestCommentsGetWithoutCredentialsExits4(t *testing.T) {
	got, exit := failure(t, nil, "comments", "get", "k1")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
}

const messagesPath = "/api/v1/messages"

// commentsPage1 is the 1st of two pages of the API's comment records.
const commentsPage1 = `{"data":[` + commentBody + `],"total":2,"lastPage":2}`

// commentsPage2 is the last page.
const commentsPage2 = `{"data":[{"id":"k2","timestamp":"2026-11-21T08:00:00.000Z","isComment":true,"contactId":"c1"}],"total":2,"lastPage":2}`

// commentsWindow is an absolute Time window, so the output is fixed.
var commentsWindow = []string{"--since", "2026-11-01", "--until", "2026-11-22T00:00:00Z"}

func commentsServer(t *testing.T, pages map[string]string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: pages})
}

func listComments(t *testing.T, srv *testutil.FakeServer, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"comments", "list"}, args...)...)
	if err != nil {
		t.Fatalf("comments list %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

func TestCommentsListPrintsTheEnvelopeWithTheWindowUsed(t *testing.T) {
	srv := commentsServer(t, map[string]string{"1": commentsPage1})
	got := listComments(t, srv, append([]string{"--contact", "c1"}, commentsWindow...)...)
	next := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"c1","list":"comments","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	want := "{\n  \"items\": [\n    " + indent(strings.TrimSuffix(commentConcise, "\n")) + "\n  ],\n" +
		"  \"next_page_token\": \"" + next + "\",\n" +
		"  \"since\": \"2026-11-01T00:00:00Z\",\n" +
		"  \"until\": \"2026-11-22T00:00:00Z\"\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestCommentsListAsksTheAPIForOneScopesCommentsInTheWindow(t *testing.T) {
	for name, tc := range map[string]struct {
		flag, key string
	}{
		"contact": {"--contact", "where[contactId]"},
		"ticket":  {"--ticket", "where[ticketId]"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := commentsServer(t, map[string]string{"1": commentsPage2})
			listComments(t, srv, append([]string{tc.flag, "x1"}, commentsWindow...)...)
			queries := srv.RequestedQueries(messagesPath)
			if len(queries) != 1 {
				t.Fatalf("API calls = %d, want 1", len(queries))
			}
			want := map[string]string{
				tc.key: "x1", "page": "1", "perPage": "15",
				"include[0]": "file", "include[1]": "contact", "include[2]": "ticket", "include[3]": "from", "include[4]": "user",
				"order[0][0]": "timestamp", "order[0][1]": "ASC",
				"where[$or][0][isComment]": "true", "where[$or][1][type]": "comment",
				"where[type][$notIn][0]": "ticket", "where[type][$notIn][1]": "summary", "where[type][$notIn][2]": "bot_action",
				"where[timestamp][$gte]": "2026-11-01T00:00:00Z", "where[timestamp][$lt]": "2026-11-22T00:00:00Z",
			}
			q := queries[0]
			if len(q) != len(want) {
				t.Errorf("query = %v, want exactly %v", q, want)
			}
			for k, v := range want {
				if q.Get(k) != v {
					t.Errorf("query %s = %q, want %q", k, q.Get(k), v)
				}
			}
		})
	}
}

func TestCommentsListReadsTheWindowFlags(t *testing.T) {
	for name, tc := range map[string]struct {
		args                 []string
		wantSince, wantUntil string
		sinceAgo, untilAgo   time.Duration
		absSince, absUntil   bool
	}{
		"durations":       {args: []string{"--since", "7d", "--until", "1h"}, sinceAgo: 7 * 24 * time.Hour, untilAgo: time.Hour},
		"the defaults":    {args: nil, sinceAgo: 24 * time.Hour, untilAgo: 0},
		"RFC 3339":        {args: []string{"--since", "2026-11-01T09:00:00-03:00", "--until", "2026-11-02T00:00:00Z"}, wantSince: "2026-11-01T12:00:00Z", wantUntil: "2026-11-02T00:00:00Z", absSince: true, absUntil: true},
		"bare dates, UTC": {args: []string{"--since", "2026-11-01", "--until", "2026-11-02"}, wantSince: "2026-11-01T00:00:00Z", wantUntil: "2026-11-02T00:00:00Z", absSince: true, absUntil: true},
	} {
		t.Run(name, func(t *testing.T) {
			srv := commentsServer(t, map[string]string{"1": commentsPage2})
			before := time.Now().UTC()
			out := listComments(t, srv, append([]string{"--contact", "c1"}, tc.args...)...)
			after := time.Now().UTC()
			var env struct {
				Since time.Time `json:"since"`
				Until time.Time `json:"until"`
			}
			if err := json.Unmarshal([]byte(out), &env); err != nil {
				t.Fatal(err)
			}
			check := func(flag string, got time.Time, abs bool, want string, ago time.Duration) {
				if abs {
					if got.Format(time.RFC3339) != want {
						t.Errorf("%s = %v, want %s", flag, got, want)
					}
					return
				}
				if got.Before(before.Add(-ago).Truncate(time.Second)) || got.After(after.Add(-ago)) {
					t.Errorf("%s = %v, want %v before now", flag, got, ago)
				}
			}
			check("since", env.Since, tc.absSince, tc.wantSince, tc.sinceAgo)
			check("until", env.Until, tc.absUntil, tc.wantUntil, tc.untilAgo)
			q := srv.RequestedQueries(messagesPath)[0]
			if q.Get("where[timestamp][$gte]") != env.Since.Format(time.RFC3339Nano) || q.Get("where[timestamp][$lt]") != env.Until.Format(time.RFC3339Nano) {
				t.Errorf("query window = %s, %s; want the envelope's %v, %v", q.Get("where[timestamp][$gte]"), q.Get("where[timestamp][$lt]"), env.Since, env.Until)
			}
		})
	}
}

// The window is resolved on the first call and frozen in the token: the
// same call repeated with the token pages the same window.
func TestCommentsListFreezesTheWindowInThePageToken(t *testing.T) {
	srv := commentsServer(t, map[string]string{"1": commentsPage1, "2": commentsPage2})
	args := []string{"--ticket", "t1", "--since", "2h", "--limit", "1"}
	var first struct {
		Next  string `json:"next_page_token"`
		Since string `json:"since"`
		Until string `json:"until"`
	}
	if err := json.Unmarshal([]byte(listComments(t, srv, args...)), &first); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	var second struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next  *string `json:"next_page_token"`
		Since string  `json:"since"`
		Until string  `json:"until"`
	}
	if err := json.Unmarshal([]byte(listComments(t, srv, append(args, "--page-token", first.Next)...)), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "k2" || second.Next != nil {
		t.Errorf("page 2 = %+v, want k2 and a null next_page_token", second)
	}
	if second.Since != first.Since || second.Until != first.Until {
		t.Errorf("page 2 window = %s, %s; want page 1's %s, %s", second.Since, second.Until, first.Since, first.Until)
	}
	queries := srv.RequestedQueries(messagesPath)
	if got := testutil.PageNumbers(queries); !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Errorf("pages = %v, want [1 2]", got)
	}
	for _, k := range []string{"where[timestamp][$gte]", "where[timestamp][$lt]", "where[ticketId]", "perPage"} {
		if queries[0].Get(k) != queries[1].Get(k) {
			t.Errorf("page 2 %s = %q, want page 1's %q", k, queries[1].Get(k), queries[0].Get(k))
		}
	}
}

func TestCommentsListUsageErrors(t *testing.T) {
	tok := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"c1","list":"comments","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"neither scope":       {[]string{}, []string{"--contact", "--ticket"}},
		"both scopes":         {[]string{"--contact", "c1", "--ticket", "t1"}, []string{"--contact", "--ticket"}},
		"bad since":           {[]string{"--contact", "c1", "--since", "yesterday"}, []string{"--since", `"yesterday"`}},
		"bad until":           {[]string{"--contact", "c1", "--until", "soon"}, []string{"--until", `"soon"`}},
		"since after until":   {[]string{"--contact", "c1", "--since", "2026-11-03", "--until", "2026-11-01"}, []string{"--since"}},
		"another since":       {[]string{"--contact", "c1", "--since", "2026-10-01", "--until", "2026-11-22T00:00:00Z", "--page-token", tok}, []string{"--page-token"}},
		"the default window":  {[]string{"--contact", "c1", "--page-token", tok}, []string{"--page-token"}},
		"another scope":       {append([]string{"--ticket", "t1", "--page-token", tok}, commentsWindow...), []string{"--page-token"}},
		"another limit":       {append([]string{"--contact", "c1", "--limit", "20", "--page-token", tok}, commentsWindow...), []string{"--limit 15"}},
		"negative limit":      {[]string{"--contact", "c1", "--limit", "-1"}, []string{"--limit"}},
		"malformed token":     {[]string{"--contact", "c1", "--page-token", "garbage!"}, []string{"--page-token"}},
		"a contacts token":    {[]string{"--contact", "c1", "--page-token", token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{}}`)}, []string{"--page-token"}},
		"unknown field":       {[]string{"--contact", "c1", "--fields", "nope"}, []string{"ticket_department"}},
		"fields and detailed": {[]string{"--contact", "c1", "--fields", "id", "--detailed"}, nil},
		"an argument":         {[]string{"k1", "--contact", "c1"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := commentsServer(t, map[string]string{"1": commentsPage2, "2": commentsPage2})
			got, exit := failure(t, envCredentials(srv), append([]string{"comments", "list"}, tc.args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
			for _, w := range tc.want {
				if !strings.Contains(got.Error.Message, w) {
					t.Errorf("message = %q, want it to contain %q", got.Error.Message, w)
				}
			}
			if n := len(srv.RequestedQueries(messagesPath)); n != 0 {
				t.Errorf("a usage error made %d API calls, want 0", n)
			}
		})
	}
}

// A usage error never depends on the environment: without credentials it
// is still exit 2, never not_authenticated.
func TestCommentsListUsageErrorsWithoutCredentials(t *testing.T) {
	for name, args := range map[string][]string{
		"neither scope": {},
		"both scopes":   {"--contact", "c1", "--ticket", "t1"},
		"bad since":     {"--contact", "c1", "--since", "yesterday"},
		"bad token":     {"--contact", "c1", "--page-token", "garbage!"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, append([]string{"comments", "list"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
}

func TestCommentsListWithoutCredentialsExits4(t *testing.T) {
	got, exit := failure(t, nil, "comments", "list", "--contact", "c1")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
}

func TestCommentsListOfARecordWithoutATimestampIsAnUnexpectedResponse(t *testing.T) {
	srv := commentsServer(t, map[string]string{"1": `{"data":[{"id":"k1","isComment":true}],"lastPage":1}`})
	got, exit := failure(t, envCredentials(srv), "comments", "list", "--contact", "c1")
	if got.Error.Code != "unexpected_response" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want unexpected_response, 1", got.Error.Code, exit)
	}
}

func TestAgentHelpForCommentsIsReadOnlyWithExamples(t *testing.T) {
	for _, verb := range []string{"list", "get"} {
		stdout, _, err := run(t, nil, "", "agent-help", "comments", verb)
		if err != nil {
			t.Fatalf("agent-help comments %s: %v", verb, err)
		}
		for _, want := range []string{"Audience: read-only", "Examples:\n", "mf-digisac comments " + verb} {
			if !strings.Contains(stdout, want) {
				t.Errorf("agent-help comments %s lacks %q:\n%s", verb, want, stdout)
			}
		}
		help, _, err := run(t, nil, "", "comments", verb, "--help")
		if err != nil {
			t.Fatalf("comments %s --help: %v", verb, err)
		}
		if n := strings.Count(help, "\n  # "); n < 1 || n > 3 {
			t.Errorf("comments %s --help has %d examples, want 1 to 3:\n%s", verb, n, help)
		}
	}
	top, _, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if !strings.Contains(top, "\n  comments ") {
		t.Errorf("agent-help does not list comments:\n%s", top)
	}
}
