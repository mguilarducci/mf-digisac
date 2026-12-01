package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const commentPath = "/api/v1/messages/7f8c2b1e-0000-4000-8000-000000000004"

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
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"comments", "get", "7f8c2b1e-0000-4000-8000-000000000004"}, args...)...)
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

func TestCommentsGetUsageErrors(t *testing.T) {
	srv := commentServer(t, commentBody)
	for name, args := range map[string][]string{
		"no id":               {},
		"two ids":             {"k1", "k2"},
		"unknown field":       {"k1", "--fields", "nope"},
		"fields and detailed": {"k1", "--fields", "id", "--detailed"},
		"a list flag":         {"k1", "--contact", listContact},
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

const messagesPath = "/api/v1/messages"

// The scope ids of comments list: every Digisac id is a UUID (ADR 0005).
const (
	listContact = "7f8c2b1e-0000-4000-8000-000000000001"
	listTicket  = "7f8c2b1e-0000-4000-8000-000000000003"
)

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
	got := listComments(t, srv, append([]string{"--contact", listContact}, commentsWindow...)...)
	next := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"` + listContact + `","list":"comments","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	want := "{\n  \"items\": [\n    " + indent(strings.TrimSuffix(commentConcise, "\n")) + "\n  ],\n" +
		"  \"next_page_token\": \"" + next + "\",\n" +
		"  \"since\": \"2026-11-01T00:00:00Z\",\n" +
		"  \"until\": \"2026-11-22T00:00:00Z\"\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

// The window is resolved on the first call and frozen in the token: the
// same call repeated with the token pages the same window.
func TestCommentsListFreezesTheWindowInThePageToken(t *testing.T) {
	srv := commentsServer(t, map[string]string{"1": commentsPage1, "2": commentsPage2})
	args := []string{"--ticket", listTicket, "--since", "2h", "--limit", "1"}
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
		t.Fatalf("pages = %v, want [1 2]", got)
	}
	for i, q := range queries {
		if got := q.Get("where[ticketId]"); got != listTicket {
			t.Errorf("request %d where[ticketId] = %q, want %s", i+1, got, listTicket)
		}
	}
	for _, k := range []string{"where[timestamp][$gte]", "where[timestamp][$lt]", "perPage"} {
		if queries[0].Get(k) != queries[1].Get(k) {
			t.Errorf("page 2 %s = %q, want page 1's %q", k, queries[1].Get(k), queries[0].Get(k))
		}
	}
}

func TestCommentsListUsageErrors(t *testing.T) {
	tok := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"` + listContact + `","list":"comments","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"neither scope":        {[]string{}, []string{"--contact", "--ticket"}},
		"both scopes":          {[]string{"--contact", listContact, "--ticket", listTicket}, []string{"--contact", "--ticket"}},
		"bad since":            {[]string{"--contact", listContact, "--since", "yesterday"}, []string{"--since", `"yesterday"`}},
		"bad until":            {[]string{"--contact", listContact, "--until", "soon"}, []string{"--until", `"soon"`}},
		"since after until":    {[]string{"--contact", listContact, "--since", "2026-11-03", "--until", "2026-11-01"}, []string{"--since"}},
		"another since":        {[]string{"--contact", listContact, "--since", "2026-10-01", "--until", "2026-11-22T00:00:00Z", "--page-token", tok}, []string{"--page-token"}},
		"the default window":   {[]string{"--contact", listContact, "--page-token", tok}, []string{"--page-token"}},
		"another scope":        {append([]string{"--ticket", listTicket, "--page-token", tok}, commentsWindow...), []string{"--page-token"}},
		"another limit":        {append([]string{"--contact", listContact, "--limit", "20", "--page-token", tok}, commentsWindow...), []string{"--limit 15"}},
		"negative limit":       {[]string{"--contact", listContact, "--limit", "-1"}, []string{"--limit"}},
		"malformed token":      {[]string{"--contact", listContact, "--page-token", "garbage!"}, []string{"--page-token"}},
		"a contacts token":     {[]string{"--contact", listContact, "--page-token", token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{}}`)}, []string{"--page-token"}},
		"unknown field":        {[]string{"--contact", listContact, "--fields", "nope"}, []string{"ticket_department"}},
		"fields and detailed":  {[]string{"--contact", listContact, "--fields", "id", "--detailed"}, nil},
		"an argument":          {[]string{"k1", "--contact", listContact}, nil},
		"a contact not a UUID": {[]string{"--contact", "c1"}, []string{`"c1"`, "UUID"}},
		"a ticket not a UUID":  {[]string{"--ticket", "t1"}, []string{`"t1"`, "UUID"}},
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
		"both scopes":   {"--contact", listContact, "--ticket", listTicket},
		"bad since":     {"--contact", listContact, "--since", "yesterday"},
		"bad token":     {"--contact", listContact, "--page-token", "garbage!"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, append([]string{"comments", "list"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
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

// Each Activity list sends the scope and the Time window its flags name;
// what the domain adds to the query is the domain's to test.
func TestEveryActivityListSendsItsFlagsToTheAPI(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want map[string]string
	}{
		"comments by contact": {[]string{"comments", "list", "--contact", listContact}, map[string]string{"where[contactId]": listContact, "where[ticketId]": ""}},
		"comments by ticket":  {[]string{"comments", "list", "--ticket", listTicket}, map[string]string{"where[ticketId]": listTicket, "where[contactId]": ""}},
		"events by ticket":    {[]string{"events", "list", "--ticket", listTicket}, map[string]string{"where[ticketId]": listTicket}},
		"messages by contact": {[]string{"messages", "list", "--contact", listContact, "--author", "bot"}, map[string]string{"where[contactId]": listContact, "where[isFromBot]": "true"}},
		"timeline by ticket":  {[]string{"timeline", "list", "--ticket", listTicket, "--limit", "7"}, map[string]string{"where[ticketId]": listTicket, "perPage": "7"}},
	} {
		t.Run(name, func(t *testing.T) {
			srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: {"1": `{"data":[],"lastPage":1}`}})
			if _, _, err := run(t, envCredentials(srv), "", append(tc.args, commentsWindow...)...); err != nil {
				t.Fatalf("%v: %v", tc.args, err)
			}
			queries := srv.RequestedQueries(messagesPath)
			if len(queries) != 1 {
				t.Fatalf("%v made %d requests, want 1", tc.args, len(queries))
			}
			q := queries[0]
			tc.want["where[timestamp][$gte]"] = "2026-11-01T00:00:00Z"
			tc.want["where[timestamp][$lt]"] = "2026-11-22T00:00:00Z"
			for k, v := range tc.want {
				if got := q.Get(k); got != v {
					t.Errorf("query %s = %q, want %q", k, got, v)
				}
			}
		})
	}
}

// comments get of a record of another kind is not_found, as the spec asks,
// at the command's boundary: its code and exit status.
func TestCommentsGetOfAnotherKindOfRecordIsNotFound(t *testing.T) {
	srv := commentServer(t, `{"id":"7f8c2b1e-0000-4000-8000-000000000004","timestamp":"2026-11-20T10:00:00Z","type":"chat","isComment":false,"text":"Hi"}`)
	got, exit := failure(t, envCredentials(srv), "comments", "get", "7f8c2b1e-0000-4000-8000-000000000004")
	if got.Error.Code != "not_found" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want not_found, 1", got.Error.Code, exit)
	}
}

func TestCommentsGetOfAnIDThatIsNotAUUIDIsAUsageError(t *testing.T) {
	srv := commentServer(t, commentBody)
	for _, id := range []string{"", "exists"} {
		got, exit := failure(t, envCredentials(srv), "comments", "get", id)
		if got.Error.Code != "usage_error" || exit != 2 {
			t.Errorf("comments get %q: code = %q, exit = %d, want usage_error, 2", id, got.Error.Code, exit)
		}
	}
	if n := len(srv.RequestedQueries(commentPath)); n != 0 {
		t.Errorf("made %d requests, want none", n)
	}
}

// The scope is chosen by the flags given: --ticket= with --contact is two
// scopes, and an empty one is no scope.
func TestCommentsListScopeIsTheFlagsGiven(t *testing.T) {
	for _, args := range [][]string{
		{"comments", "list", "--contact=" + listContact, "--ticket="},
		{"comments", "list", "--contact="},
		{"comments", "list", "--ticket", ""},
	} {
		got, exit := failure(t, nil, args...)
		if got.Error.Code != "usage_error" || exit != 2 {
			t.Errorf("%v: code = %q, exit = %d, want usage_error, 2", args, got.Error.Code, exit)
		}
	}
}
