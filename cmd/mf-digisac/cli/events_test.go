package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const eventPath = "/api/v1/messages/e1"

// eventBody is the fake API's ticket transfer e1. Besides the keys the CLI
// prints, it carries keys that must never reach stdout.
const eventBody = `{
  "id": "e1", "timestamp": "2026-11-20T10:00:00.000-03:00",
  "type": "ticket", "isComment": false, "isFromMe": true, "origin": "ticket", "sent": false,
  "text": null,
  "contactId": "c1", "ticketId": "t1", "userId": "u1",
  "serviceId": "s1", "ticketUserId": "u2", "ticketDepartmentId": "d2",
  "accountId": "acc_should_not_print",
  "createdAt": "2026-11-20T13:00:01.000Z", "updatedAt": "2026-11-20T13:00:02.000Z",
  "data": {
    "ticketOpen": false, "ticketTransfer": true, "ticketClose": false,
    "secret": "secret_should_not_print",
    "ticketTransferSnapshot": {
      "byUserId": "u1", "comments": "Billing question", "createdAt": "2026-11-20T13:00:00.000Z",
      "fromDepartmentId": "d1", "fromDistribution": false, "fromUserId": "u1",
      "toDepartmentId": "d2", "toUserId": "u2"
    }
  },
  "contact": {"id": "c1", "name": "Maria", "accountId": "acc_should_not_print"},
  "ticket": {"id": "t1", "protocol": "2026112000001"},
  "user": {"id": "u1", "name": "Ada Lovelace", "email": "ada_should_not_print@example.com"}
}`

const eventConcise = `{
  "id": "e1",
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
  "text": "Billing question",
  "type": "ticket_transfer",
  "assignment": {
    "from": {
      "user": {
        "id": "u1",
        "name": null
      },
      "department": {
        "id": "d1",
        "name": null
      }
    },
    "to": {
      "user": {
        "id": "u2",
        "name": null
      },
      "department": {
        "id": "d2",
        "name": null
      }
    }
  }
}
`

// eventDetailedTail is what the Detailed view prints after the Concise
// fields.
const eventDetailedTail = `  "created_at": "2026-11-20T13:00:01Z",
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
    "id": "d2",
    "name": null
  },
  "deleted_at": null
}
`

func eventServer(t *testing.T, body string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{eventPath: {"": body}})
}

func getEventCmd(t *testing.T, body string, args ...string) (stdout string, srv *testutil.FakeServer) {
	t.Helper()
	srv = eventServer(t, body)
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"events", "get", "e1"}, args...)...)
	if err != nil {
		t.Fatalf("events get %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout, srv
}

func TestEventsGetPrintsTheConciseView(t *testing.T) {
	stdout, _ := getEventCmd(t, eventBody)
	if stdout != eventConcise {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, eventConcise)
	}
}

func TestEventsGetDetailedPrintsEveryFieldWithUnreturnedLabelsNull(t *testing.T) {
	stdout, srv := getEventCmd(t, eventBody, "--detailed")
	want := strings.TrimSuffix(eventConcise, "\n}\n") + ",\n" + eventDetailedTail
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
	if n := len(srv.RequestedQueries(eventPath)); n != 1 {
		t.Errorf("API calls = %d, want 1: never an extra call for a label", n)
	}
}

func TestEventsGetNeverPrintsTheRawObject(t *testing.T) {
	stdout, _ := getEventCmd(t, eventBody, "--detailed")
	for _, leak := range []string{"accountId", "acc_should_not_print", "secret_should_not_print", "ada_should_not_print", "ticketTransferSnapshot", "byUserId", "fromDistribution"} {
		if strings.Contains(stdout, leak) {
			t.Errorf("stdout contains %q", leak)
		}
	}
}

// A summary is by Digisac, holds its text and records no assignment.
func TestEventsGetOfASummaryPrintsANullAssignment(t *testing.T) {
	stdout, _ := getEventCmd(t, `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","text":"Refund asked"}`,
		"--fields", "author,text,type,assignment")
	want := `{
  "author": {
    "kind": "digisac",
    "id": null,
    "name": null
  },
  "text": "Refund asked",
  "type": "summary",
  "assignment": null
}
`
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestEventsGetOfAnUnknownTicketShapePrintsTheTypeAsUnknown(t *testing.T) {
	stdout, _ := getEventCmd(t, `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","data":{}}`, "--fields", "id,type")
	want := "{\n  \"id\": \"e1\",\n  \"type\": \"unknown{ticket}\"\n}\n"
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestEventsGetOfAMessageOrACommentIsNotFound(t *testing.T) {
	for name, body := range map[string]string{
		"a message": `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"text":"hi"}`,
		"a comment": `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, envCredentials(eventServer(t, body)), "events", "get", "e1")
			if got.Error.Code != "not_found" || exit != 1 {
				t.Errorf("code = %q, exit = %d, want not_found, 1", got.Error.Code, exit)
			}
		})
	}
}

func TestEventsGetUsageErrors(t *testing.T) {
	srv := eventServer(t, eventBody)
	for name, args := range map[string][]string{
		"no id":               {},
		"unknown field":       {"e1", "--fields", "nope"},
		"fields and detailed": {"e1", "--fields", "id", "--detailed"},
		"a list flag":         {"e1", "--ticket", "t1"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, envCredentials(srv), append([]string{"events", "get"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
	if n := len(srv.RequestedQueries(eventPath)); n != 0 {
		t.Errorf("usage errors made %d API calls, want 0", n)
	}
}

func TestEventsGetWithoutCredentialsExits4(t *testing.T) {
	got, exit := failure(t, nil, "events", "get", "e1")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
}

// eventsPage1 is the 1st of two pages of the API's event records.
const eventsPage1 = `{"data":[` + eventBody + `],"total":2,"lastPage":2}`

// eventsPage2 is the last page.
const eventsPage2 = `{"data":[{"id":"e2","timestamp":"2026-11-21T08:00:00.000Z","type":"summary","contactId":"c1"}],"total":2,"lastPage":2}`

func eventsServer(t *testing.T, pages map[string]string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: pages})
}

func listEvents(t *testing.T, srv *testutil.FakeServer, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"events", "list"}, args...)...)
	if err != nil {
		t.Fatalf("events list %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

func TestEventsListPrintsTheEnvelopeWithTheWindowUsed(t *testing.T) {
	srv := eventsServer(t, map[string]string{"1": eventsPage1})
	got := listEvents(t, srv, append([]string{"--contact", "c1"}, commentsWindow...)...)
	next := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"c1","list":"events","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	want := "{\n  \"items\": [\n    " + indent(strings.TrimSuffix(eventConcise, "\n")) + "\n  ],\n" +
		"  \"next_page_token\": \"" + next + "\",\n" +
		"  \"since\": \"2026-11-01T00:00:00Z\",\n" +
		"  \"until\": \"2026-11-22T00:00:00Z\"\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestEventsListAsksTheAPIForOneScopesEventsInTheWindow(t *testing.T) {
	for name, tc := range map[string]struct {
		flag, key string
	}{
		"contact": {"--contact", "where[contactId]"},
		"ticket":  {"--ticket", "where[ticketId]"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := eventsServer(t, map[string]string{"1": eventsPage2})
			listEvents(t, srv, append([]string{tc.flag, "x1"}, commentsWindow...)...)
			queries := srv.RequestedQueries(messagesPath)
			if len(queries) != 1 {
				t.Fatalf("API calls = %d, want 1", len(queries))
			}
			want := map[string]string{
				tc.key: "x1", "page": "1", "perPage": "15",
				"include[0]": "file", "include[1]": "contact", "include[2]": "ticket", "include[3]": "from", "include[4]": "user",
				"order[0][0]": "timestamp", "order[0][1]": "ASC",
				"where[type][$in][0]": "ticket", "where[type][$in][1]": "summary", "where[type][$in][2]": "bot_action",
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

// The window is frozen in the token: the next page asks for the same one.
func TestEventsListPagesWithTheTokenInTheSameWindow(t *testing.T) {
	srv := eventsServer(t, map[string]string{"1": eventsPage1, "2": eventsPage2})
	args := []string{"--ticket", "t1", "--since", "2h", "--limit", "1"}
	var first struct {
		Next string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(listEvents(t, srv, args...)), &first); err != nil {
		t.Fatal(err)
	}
	var second struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next *string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(listEvents(t, srv, append(args, "--page-token", first.Next)...)), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "e2" || second.Next != nil {
		t.Errorf("page 2 = %+v, want e2 and a null next_page_token", second)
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

// A usage error is exit 2 with or without credentials, and calls no API.
func TestEventsListUsageErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"neither scope":       {[]string{}, []string{"--contact", "--ticket"}},
		"both scopes":         {[]string{"--contact", "c1", "--ticket", "t1"}, []string{"--contact", "--ticket"}},
		"bad since":           {[]string{"--contact", "c1", "--since", "yesterday"}, []string{"--since"}},
		"negative limit":      {[]string{"--contact", "c1", "--limit", "-1"}, []string{"--limit"}},
		"malformed token":     {[]string{"--contact", "c1", "--page-token", "garbage!"}, []string{"--page-token"}},
		"unknown field":       {[]string{"--contact", "c1", "--fields", "nope"}, []string{"assignment"}},
		"fields and detailed": {[]string{"--contact", "c1", "--fields", "id", "--detailed"}, nil},
		"an argument":         {[]string{"e1", "--contact", "c1"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := eventsServer(t, map[string]string{"1": eventsPage2})
			for env, vars := range map[string]map[string]string{"with credentials": envCredentials(srv), "without": nil} {
				got, exit := failure(t, vars, append([]string{"events", "list"}, tc.args...)...)
				if got.Error.Code != "usage_error" || exit != 2 {
					t.Errorf("%s: code = %q, exit = %d, want usage_error, 2 (%s)", env, got.Error.Code, exit, got.Error.Message)
				}
				for _, w := range tc.want {
					if !strings.Contains(got.Error.Message, w) {
						t.Errorf("%s: message = %q, want it to contain %q", env, got.Error.Message, w)
					}
				}
			}
			if n := len(srv.RequestedQueries(messagesPath)); n != 0 {
				t.Errorf("a usage error made %d API calls, want 0", n)
			}
		})
	}
}

func TestEventsListWithoutCredentialsExits4(t *testing.T) {
	got, exit := failure(t, nil, "events", "list", "--contact", "c1")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
}

func TestEventsListOfARecordWithoutATimestampIsAnUnexpectedResponse(t *testing.T) {
	srv := eventsServer(t, map[string]string{"1": `{"data":[{"id":"e1","type":"summary"}],"lastPage":1}`})
	got, exit := failure(t, envCredentials(srv), "events", "list", "--contact", "c1")
	if got.Error.Code != "unexpected_response" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want unexpected_response, 1", got.Error.Code, exit)
	}
}

func TestAgentHelpForEventsIsReadOnlyWithExamples(t *testing.T) {
	for _, verb := range []string{"list", "get"} {
		stdout, _, err := run(t, nil, "", "agent-help", "events", verb)
		if err != nil {
			t.Fatalf("agent-help events %s: %v", verb, err)
		}
		for _, want := range []string{"Audience: read-only", "Examples:\n", "mf-digisac events " + verb} {
			if !strings.Contains(stdout, want) {
				t.Errorf("agent-help events %s lacks %q:\n%s", verb, want, stdout)
			}
		}
		help, _, err := run(t, nil, "", "events", verb, "--help")
		if err != nil {
			t.Fatalf("events %s --help: %v", verb, err)
		}
		if n := strings.Count(help, "\n  # "); n < 1 || n > 3 {
			t.Errorf("events %s --help has %d examples, want 1 to 3:\n%s", verb, n, help)
		}
	}
	top, _, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if !strings.Contains(top, "\n  events ") {
		t.Errorf("agent-help does not list events:\n%s", top)
	}
}

// A record of an Event type marked isComment is an Event, never a Comment,
// so it shows under one noun only.
func TestACommentMarkedEventRecordIsAnEventAndNotAComment(t *testing.T) {
	body := `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","isComment":true,"data":{"ticketClose":true}}`
	stdout, _ := getEventCmd(t, body, "--fields", "id,type")
	if want := "{\n  \"id\": \"e1\",\n  \"type\": \"ticket_close\"\n}\n"; stdout != want {
		t.Errorf("events get stdout =\n%s\nwant\n%s", stdout, want)
	}
	srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{commentPath: {"": strings.Replace(body, `"e1"`, `"k1"`, 1)}})
	got, exit := failure(t, envCredentials(srv), "comments", "get", "k1")
	if got.Error.Code != "not_found" || exit != 1 {
		t.Errorf("comments get: code = %q, exit = %d, want not_found, 1", got.Error.Code, exit)
	}
}
