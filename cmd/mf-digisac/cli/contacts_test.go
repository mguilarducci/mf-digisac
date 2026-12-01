package cli

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const contactPath = "/api/v1/contacts/7f8c2b1e-0000-4000-8000-000000000001"

// contactBody is the fake API's contact c1. Besides the keys the CLI prints,
// it carries keys that must never reach stdout.
const contactBody = `{
  "id": "c1", "idFromService": "5511900000000@c.us",
  "name": "Maria", "internalName": null, "alternativeName": "Mary",
  "isGroup": false, "isBroadcast": false, "isMe": false, "isMyContact": true,
  "hadChat": true, "visible": true, "status": "absent", "isSilenced": false,
  "data": {"number": "5511900000000", "botIsRunning": false,
    "webchat": {"followUpToken": "secret_should_not_print"}},
  "note": null, "unread": 2,
  "lastMessageAt": "2026-02-01T12:00:00.000Z",
  "lastContactMessageAt": "2026-02-01T09:00:00.000-03:00",
  "unsubscribed": false, "block": null, "dataBlock": null, "origin": "api",
  "archivedAt": null, "accountId": "acc_should_not_print", "serviceId": "s1",
  "defaultDepartmentId": null, "defaultUserId": "u1", "currentTicketId": "t1",
  "lastMessageId": "m1", "personId": null,
  "contactBlockListControlId": "ctl_should_not_print",
  "createdAt": "2025-12-01T00:00:00.000Z", "updatedAt": "2026-02-01T12:00:00.000Z", "deletedAt": null,
  "service": {"id": "s1", "name": "Support"},
  "currentTicket": {"id": "t1", "protocol": "P-1"},
  "tags": [{"id": "g1", "label": "VIP"}],
  "customFields": {"Plan": {"name": "Plan", "type": "list", "value": "gold", "id": "v1", "fieldId": "f1"}}
}`

const contactConcise = `{
  "id": "c1",
  "name": "Maria",
  "internal_name": null,
  "alternative_name": "Mary",
  "type": "individual",
  "phone": "5511900000000",
  "email": null,
  "handle": "5511900000000@c.us",
  "service": {
    "id": "s1",
    "name": "Support"
  },
  "current_ticket": {
    "id": "t1",
    "protocol": "P-1"
  },
  "last_message_at": "2026-02-01T12:00:00Z",
  "last_contact_message_at": "2026-02-01T12:00:00Z",
  "unread": 2,
  "archived": false,
  "visible": true
}
`

// contactDetailedTail is what the Detailed view prints after the Concise
// fields.
const contactDetailedTail = `  "archived_at": null,
  "created_at": "2025-12-01T00:00:00Z",
  "updated_at": "2026-02-01T12:00:00Z",
  "deleted_at": null,
  "last_message": {
    "id": "m1"
  },
  "status": "absent",
  "origin": "api",
  "saved": true,
  "had_chat": true,
  "silenced": false,
  "unsubscribed": false,
  "bot_running": false,
  "note": null,
  "accepted_term_at": null,
  "hsm_expires_at": null,
  "default_user": {
    "id": "u1",
    "name": null
  },
  "default_department": null,
  "person": null,
  "block": null,
  "info": null,
  "whatsapp": null,
  "group": null,
  "tags": [
    {
      "id": "g1",
      "name": "VIP"
    }
  ],
  "custom_fields": [
    {
      "name": "Plan",
      "type": "list",
      "value": "gold"
    }
  ]
}
`

// contactServer serves contact c1 with body.
func contactServer(t *testing.T, body string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{contactPath: {"": body}})
}

func getContactCmd(t *testing.T, args ...string) string {
	t.Helper()
	srv := contactServer(t, contactBody)
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001"}, args...)...)
	if err != nil {
		t.Fatalf("contacts get %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

func TestContactsGetPrintsTheConciseView(t *testing.T) {
	stdout := getContactCmd(t)
	if stdout != contactConcise {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, contactConcise)
	}
}

func TestContactsGetDetailedPrintsEveryField(t *testing.T) {
	stdout := getContactCmd(t, "--detailed")
	want := strings.TrimSuffix(contactConcise, "\n}\n") + ",\n" + contactDetailedTail
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestContactsGetNeverPrintsTheRawObject(t *testing.T) {
	stdout := getContactCmd(t, "--detailed")
	for _, leak := range []string{"accountId", "acc_should_not_print", "ctl_should_not_print", "secret_should_not_print", "webchat", "idFromService"} {
		if strings.Contains(stdout, leak) {
			t.Errorf("stdout contains %q", leak)
		}
	}
}

func TestContactsGetFieldsPrintsThoseFieldsInSchemaOrder(t *testing.T) {
	stdout := getContactCmd(t, "--fields", "tags,id,unread")
	want := `{
  "id": "c1",
  "unread": 2,
  "tags": [
    {
      "id": "g1",
      "name": "VIP"
    }
  ]
}
`
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestContactsGetUsageErrors(t *testing.T) {
	srv := contactServer(t, contactBody)
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"no id":               {[]string{"contacts", "get"}, nil},
		"unknown field":       {[]string{"contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001", "--fields", "id,nope"}, []string{`"nope"`, "id, name, internal_name", "custom_fields"}},
		"empty fields":        {[]string{"contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001", "--fields", ""}, nil},
		"fields and detailed": {[]string{"contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001", "--fields", "id", "--detailed"}, []string{"--fields", "--detailed"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, envCredentials(srv), tc.args...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
			}
			for _, w := range tc.want {
				if !strings.Contains(got.Error.Message, w) {
					t.Errorf("message = %q, want it to contain %q", got.Error.Message, w)
				}
			}
		})
	}
	if n := len(srv.RequestedQueries(contactPath)); n != 0 {
		t.Errorf("usage errors made %d API calls, want 0", n)
	}
}

// contactsGetFails runs contacts get against srv and returns its error line.
func contactsGetFails(t *testing.T, srv *testutil.FakeServer, id string) (errorLine, int) {
	t.Helper()
	return failure(t, envCredentials(srv), "contacts", "get", id)
}

func TestContactsGetAsksForTheIncludesItPrints(t *testing.T) {
	srv := contactServer(t, contactBody)
	if _, _, err := run(t, envCredentials(srv), "", "contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001"); err != nil {
		t.Fatal(err)
	}
	q := srv.RequestedQueries(contactPath)
	if len(q) != 1 {
		t.Fatalf("queries = %v, want one", q)
	}
	for key, want := range map[string]string{
		"include[0]":             "service",
		"include[1]":             "currentTicket",
		"include[2]":             "tags",
		"include[3][model]":      "customFieldValues",
		"include[3][include][0]": "customField",
		"formatCustomFields":     "true",
	} {
		if got := q[0].Get(key); got != want {
			t.Errorf("query %s = %q, want %q", key, got, want)
		}
	}
}

func TestContactsGetMapsTheAPIOutcomesToCodes(t *testing.T) {
	const id = "7f8c2b1e-0000-4000-8000-000000000001"
	for name, c := range map[string]struct {
		srv  *testutil.FakeServer
		code string
	}{
		"404":            {testutil.NewFakeDigisac(t, defaultRoutes), "not_found"},
		"empty response": {contactServer(t, ""), "not_found"},
		"no usable id":   {contactServer(t, `{"name":"Maria"}`), "unexpected_response"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := contactsGetFails(t, c.srv, id)
			if got.Error.Code != c.code || exit != 1 {
				t.Errorf("code = %q, exit = %d, want %s, 1", got.Error.Code, exit, c.code)
			}
		})
	}
	t.Run("upstream failure", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, `{"message":"down"}`, http.StatusBadGateway)
		}))
		t.Cleanup(srv.Close)
		got, exit := failure(t, map[string]string{"DIGISAC_URL": srv.URL + "/api/v1", "DIGISAC_TOKEN": testutil.FakeToken}, "contacts", "get", id)
		if got.Error.Code != "api_error" || exit != 1 {
			t.Errorf("code = %q, exit = %d, want api_error, 1", got.Error.Code, exit)
		}
	})
}

func TestContactsGetOfAnIDThatIsNotAUUIDIsAUsageError(t *testing.T) {
	srv := fakeDigisac(t)
	got, exit := contactsGetFails(t, srv, "exists")
	if got.Error.Code != "usage_error" || exit != 2 {
		t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
	}
}

func TestContactsHasAnExample(t *testing.T) {
	stdout, _, err := run(t, nil, "", "contacts", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "Examples:\n") || !strings.Contains(stdout, "contacts get ") {
		t.Errorf("contacts --help has no contacts get example:\n%s", stdout)
	}
}

const contactsPath = "/api/v1/contacts"

// contactsPage1 is the 1st of two pages of the API's contact list.
const contactsPage1 = `{"data":[` + contactBody + `],"total":2,"lastPage":2}`

// contactsPage2 is the last page.
const contactsPage2 = `{"data":[{"id":"c2","name":"Joao","serviceId":"s1","service":{"id":"s1","name":"Support"}}],"total":2,"lastPage":2}`

func contactsServer(t *testing.T, pages map[string]string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{contactsPath: pages})
}

func listContacts(t *testing.T, srv *testutil.FakeServer, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"contacts", "list"}, args...)...)
	if err != nil {
		t.Fatalf("contacts list %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

// token is the page token of the JSON tok, as the spec defines it.
func token(tok string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(tok))
}

func indent(s string) string {
	return strings.ReplaceAll(s, "\n", "\n    ")
}

func TestContactsListPrintsTheEnvelopeWithConciseItems(t *testing.T) {
	srv := contactsServer(t, map[string]string{"1": contactsPage1})
	got := listContacts(t, srv)
	next := token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{}}`)
	want := "{\n  \"items\": [\n    " + indent(strings.TrimSuffix(contactConcise, "\n")) + "\n  ],\n" +
		"  \"next_page_token\": \"" + next + "\",\n" +
		"  \"since\": null,\n" +
		"  \"until\": null\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestContactsListPageTokenRoundTrip(t *testing.T) {
	srv := contactsServer(t, map[string]string{"1": contactsPage1, "2": contactsPage2})
	args := []string{"--type", "individual", "--service", "s1", "--search", "jo", "--limit", "1"}
	var first struct {
		Next string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(listContacts(t, srv, args...)), &first); err != nil {
		t.Fatal(err)
	}
	var second struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next *string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(listContacts(t, srv, append(args, "--page-token", first.Next)...)), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "c2" || second.Next != nil {
		t.Errorf("page 2 = %+v, want c2 and a null next_page_token", second)
	}
	queries := srv.RequestedQueries(contactsPath)
	if got := testutil.PageNumbers(queries); !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Fatalf("pages = %v, want [1 2], one API call per CLI page", got)
	}
	// The resumed request repeats every filter and the limit: only page moves.
	opening, resumed := maps.Clone(queries[0]), maps.Clone(queries[1])
	delete(opening, "page")
	delete(resumed, "page")
	if !reflect.DeepEqual(resumed, opening) {
		t.Errorf("page 2 query = %v, want page 1's %v", resumed, opening)
	}
}

func TestContactsListFiltersInTheAPIQuery(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		key  string
		want string
	}{
		"service": {[]string{"--service", "s9"}, "where[serviceId]", "s9"},
		"search":  {[]string{"--search", "Ana"}, "where[$or][0][name][$iLike]", "%Ana%"},
		"type":    {[]string{"--type", "self"}, "where[isMe]", "true"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := contactsServer(t, map[string]string{"1": contactsPage2})
			listContacts(t, srv, tc.args...)
			q := srv.RequestedQueries(contactsPath)[0]
			if got := q.Get(tc.key); got != tc.want {
				t.Errorf("%s = %q, want %q (query %v)", tc.key, got, tc.want, q)
			}
		})
	}
}

func TestContactsListOfNoContactsIsAnEmptyPage(t *testing.T) {
	srv := contactsServer(t, map[string]string{"1": `{"data":[],"total":0,"lastPage":1}`})
	got := listContacts(t, srv)
	want := "{\n  \"items\": [],\n  \"next_page_token\": null,\n  \"since\": null,\n  \"until\": null\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestContactsListAppliesTheViewToEachItem(t *testing.T) {
	srv := contactsServer(t, map[string]string{"2": contactsPage2})
	tok := token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{}}`)
	got := listContacts(t, srv, "--fields", "name,id", "--page-token", tok)
	want := "{\n  \"items\": [\n    {\n      \"id\": \"c2\",\n      \"name\": \"Joao\"\n    }\n  ],\n" +
		"  \"next_page_token\": null,\n  \"since\": null,\n  \"until\": null\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
	detailed := listContacts(t, srv, "--detailed", "--page-token", tok)
	if !strings.Contains(detailed, `"created_at": null`) || !strings.Contains(detailed, `"group": null`) {
		t.Errorf("--detailed lacks the Detailed fields:\n%s", detailed)
	}
	// The list never fetches tags or custom fields, so it never prints them:
	// an empty list would claim the Contact has none.
	if strings.Contains(detailed, `"tags"`) || strings.Contains(detailed, `"custom_fields"`) {
		t.Errorf("list --detailed prints fields it never fetched:\n%s", detailed)
	}
}

func TestContactsListUsageErrors(t *testing.T) {
	tok := token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{"type":"group"}}`)
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"unknown type":      {[]string{"--type", "person"}, []string{`"person"`, "individual, group, broadcast, self"}},
		"empty type":        {[]string{"--type", ""}, []string{`""`, "individual, group, broadcast, self"}},
		"negative limit":    {[]string{"--limit", "-1"}, []string{"--limit"}},
		"malformed token":   {[]string{"--page-token", "garbage!"}, []string{"--page-token"}},
		"another filter":    {[]string{"--type", "self", "--page-token", tok}, []string{"--page-token"}},
		"a dropped filter":  {[]string{"--page-token", tok}, []string{"--page-token"}},
		"another limit":     {[]string{"--type", "group", "--limit", "20", "--page-token", tok}, []string{"--limit 15"}},
		"fields + detailed": {[]string{"--fields", "id", "--detailed"}, nil},
		"unknown field":     {[]string{"--fields", "nope"}, []string{`"nope"`, "id, name, internal_name", "group"}},
		"a get-only field":  {[]string{"--fields", "id,tags"}, []string{`"tags"`, "group"}},
		"another get-only":  {[]string{"--fields", "custom_fields"}, []string{`"custom_fields"`, "group"}},
		"--page":            {[]string{"--page", "2"}, nil},
		"--per-page":        {[]string{"--per-page", "2"}, nil},
		"--all":             {[]string{"--all"}, nil},
		"an argument":       {[]string{"c1"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := contactsServer(t, map[string]string{"1": contactsPage2, "2": contactsPage2})
			got, exit := failure(t, envCredentials(srv), append([]string{"contacts", "list"}, tc.args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
			for _, w := range tc.want {
				if !strings.Contains(got.Error.Message, w) {
					t.Errorf("message = %q, want it to contain %q", got.Error.Message, w)
				}
			}
			if n := len(srv.RequestedQueries(contactsPath)); n != 0 {
				t.Errorf("a usage error made %d API calls, want 0", n)
			}
		})
	}
}

// A usage error never depends on the environment: without credentials it
// is still exit 2, never not_authenticated.
func TestContactsListUsageErrorsWithoutCredentials(t *testing.T) {
	tok := token(`{"page":2,"per_page":15,"since":null,"until":null,"filters":{"type":"group"}}`)
	for name, args := range map[string][]string{
		"unknown type":    {"--type", "person"},
		"negative limit":  {"--limit", "-1"},
		"malformed token": {"--page-token", "garbage!"},
		"another filter":  {"--type", "self", "--page-token", tok},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, append([]string{"contacts", "list"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
}

func TestContactsListHasNoContactAlias(t *testing.T) {
	got, exit := failure(t, nil, "contact", "list")
	if got.Error.Code != "usage_error" || exit != 2 {
		t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
	}
}

func TestAgentHelpForContactsListIsReadOnlyWithExamples(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "contacts", "list")
	if err != nil {
		t.Fatalf("agent-help contacts list: %v", err)
	}
	for _, want := range []string{"Audience: read-only", "Examples:\n", "mf-digisac contacts list --type individual", "--page-token string", "--limit int"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
	help, _, err := run(t, nil, "", "contacts", "list", "--help")
	if err != nil {
		t.Fatalf("contacts list --help: %v", err)
	}
	if n := strings.Count(help, "\n  # "); n < 1 || n > 3 {
		t.Errorf("--help has %d examples, want 1 to 3:\n%s", n, help)
	}
}
