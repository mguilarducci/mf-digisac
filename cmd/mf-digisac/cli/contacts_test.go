package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const contactPath = "/api/v1/contacts/c1"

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

func getContactCmd(t *testing.T, args ...string) (stdout string, srv *testutil.FakeServer) {
	t.Helper()
	srv = contactServer(t, contactBody)
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"contacts", "get", "c1"}, args...)...)
	if err != nil {
		t.Fatalf("contacts get %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout, srv
}

func TestContactsGetPrintsTheConciseView(t *testing.T) {
	stdout, _ := getContactCmd(t)
	if stdout != contactConcise {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, contactConcise)
	}
}

func TestContactsGetDetailedPrintsEveryField(t *testing.T) {
	stdout, _ := getContactCmd(t, "--detailed")
	want := strings.TrimSuffix(contactConcise, "\n}\n") + ",\n" + contactDetailedTail
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestContactsGetNeverPrintsTheRawObject(t *testing.T) {
	stdout, _ := getContactCmd(t, "--detailed")
	for _, leak := range []string{"accountId", "acc_should_not_print", "ctl_should_not_print", "secret_should_not_print", "webchat", "idFromService"} {
		if strings.Contains(stdout, leak) {
			t.Errorf("stdout contains %q", leak)
		}
	}
}

func TestContactsGetFieldsPrintsThoseFieldsInSchemaOrder(t *testing.T) {
	stdout, _ := getContactCmd(t, "--fields", "tags,id,unread")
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

func TestContactsGetAsksForTheSpecsIncludes(t *testing.T) {
	_, srv := getContactCmd(t)
	queries := srv.RequestedQueries(contactPath)
	if len(queries) != 1 {
		t.Fatalf("requests = %d, want 1", len(queries))
	}
	want := map[string]string{
		"include[0]":             "service",
		"include[1]":             "currentTicket",
		"include[2]":             "tags",
		"include[3][model]":      "customFieldValues",
		"include[3][include][0]": "customField",
		"formatCustomFields":     "true",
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
}

func TestContactsGetUsageErrors(t *testing.T) {
	srv := contactServer(t, contactBody)
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"no id":               {[]string{"contacts", "get"}, nil},
		"unknown field":       {[]string{"contacts", "get", "c1", "--fields", "id,nope"}, []string{`"nope"`, "id, name, internal_name", "custom_fields"}},
		"empty fields":        {[]string{"contacts", "get", "c1", "--fields", ""}, nil},
		"fields and detailed": {[]string{"contacts", "get", "c1", "--fields", "id", "--detailed"}, []string{"--fields", "--detailed"}},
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

func TestContactsGetRuntimeErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		body, token, code string
		exit              int
	}{
		"empty 200":      {"", testutil.FakeToken, "not_found", 1},
		"no id":          {`{"name":"Maria"}`, testutil.FakeToken, "unexpected_response", 1},
		"rejected token": {contactBody, "tok_wrong", "token_rejected", 1},
	} {
		t.Run(name, func(t *testing.T) {
			srv := contactServer(t, tc.body)
			env := envCredentials(srv)
			env["DIGISAC_TOKEN"] = tc.token
			got, exit := failure(t, env, "contacts", "get", "c1")
			if got.Error.Code != tc.code || exit != tc.exit {
				t.Errorf("code = %q, exit = %d, want %s, %d", got.Error.Code, exit, tc.code, tc.exit)
			}
		})
	}
}

func TestContactsGetOfAnIDTheAPIDoesNotKnowIsNotFound(t *testing.T) {
	srv := contactServer(t, contactBody)
	got, exit := failure(t, envCredentials(srv), "contacts", "get", "c2")
	if got.Error.Code != "not_found" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want not_found, 1", got.Error.Code, exit)
	}
}

func TestContactsGetWithoutCredentialsExits4(t *testing.T) {
	got, exit := failure(t, nil, "contacts", "get", "c1")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
}

func TestContactsGetOfAnAPIErrorStatusIsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	env := map[string]string{"DIGISAC_URL": srv.URL, "DIGISAC_TOKEN": testutil.FakeToken}

	got, exit := failure(t, env, "contacts", "get", "c1")
	if got.Error.Code != "api_error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want api_error, 1", got.Error.Code, exit)
	}
}

func TestContactsGetWithNoAnswerIsANetworkError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	env := map[string]string{"DIGISAC_URL": url, "DIGISAC_TOKEN": testutil.FakeToken}

	got, exit := failure(t, env, "contacts", "get", "c1")
	if got.Error.Code != "network_error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want network_error, 1", got.Error.Code, exit)
	}
}
