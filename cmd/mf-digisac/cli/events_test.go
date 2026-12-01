package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const eventPath = "/api/v1/messages/7f8c2b1e-0000-4000-8000-000000006531"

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
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"events", "get", "7f8c2b1e-0000-4000-8000-000000006531"}, args...)...)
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

func TestEventsGetUsageErrors(t *testing.T) {
	srv := eventServer(t, eventBody)
	for name, args := range map[string][]string{
		"no id":               {},
		"unknown field":       {"e1", "--fields", "nope"},
		"fields and detailed": {"e1", "--fields", "id", "--detailed"},
		"a list flag":         {"e1", "--ticket", listTicket},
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
	got := listEvents(t, srv, append([]string{"--contact", listContact}, commentsWindow...)...)
	next := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"` + listContact + `","list":"events","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	want := "{\n  \"items\": [\n    " + indent(strings.TrimSuffix(eventConcise, "\n")) + "\n  ],\n" +
		"  \"next_page_token\": \"" + next + "\",\n" +
		"  \"since\": \"2026-11-01T00:00:00Z\",\n" +
		"  \"until\": \"2026-11-22T00:00:00Z\"\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

// The window is frozen in the token: the next page asks for the same one.
func TestEventsListPagesWithTheTokenInTheSameWindow(t *testing.T) {
	srv := eventsServer(t, map[string]string{"1": eventsPage1, "2": eventsPage2})
	args := []string{"--ticket", listTicket, "--since", "2h", "--limit", "1"}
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
		"both scopes":         {[]string{"--contact", listContact, "--ticket", listTicket}, []string{"--contact", "--ticket"}},
		"bad since":           {[]string{"--contact", listContact, "--since", "yesterday"}, []string{"--since"}},
		"negative limit":      {[]string{"--contact", listContact, "--limit", "-1"}, []string{"--limit"}},
		"malformed token":     {[]string{"--contact", listContact, "--page-token", "garbage!"}, []string{"--page-token"}},
		"unknown field":       {[]string{"--contact", listContact, "--fields", "nope"}, []string{"assignment"}},
		"fields and detailed": {[]string{"--contact", listContact, "--fields", "id", "--detailed"}, nil},
		"an argument":         {[]string{"e1", "--contact", listContact}, nil},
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
