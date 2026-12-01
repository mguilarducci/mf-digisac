package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const messagePath = "/api/v1/messages/7f8c2b1e-0000-4000-8000-000000006d31"

// messageBody is the fake API's message m1, sent by a member of a group,
// with one reaction. Besides the keys the CLI prints, it carries keys that
// must never reach stdout, such as the File's signed url.
const messageBody = `{
  "id": "m1", "timestamp": "2026-11-20T10:00:00.000-03:00",
  "type": "image", "isComment": false, "isFromMe": false, "isFromBot": false,
  "text": "the photo",
  "contactId": "g1", "ticketId": "t1", "userId": null, "fromId": "c9",
  "serviceId": "s1", "ticketUserId": "u2", "ticketDepartmentId": "d1",
  "accountId": "acc_should_not_print", "quotedMessageId": "m0", "reactionParentMessageId": null,
  "obfuscated": false, "origin": null, "deletedAt": null, "sent": true,
  "createdAt": "2026-11-20T13:00:01.000Z", "updatedAt": "2026-11-20T13:00:02.000Z",
  "data": {"ack": 3, "hasReaction": true, "secret": "secret_should_not_print"},
  "mentionedList": [{"id": "c7", "name": "Bruno", "idFromService": "wa_should_not_print"}],
  "file": {"id": "f1", "url": "https://storage.example.com/signed_should_not_print", "name": "photo.jpg",
    "publicFilename": "f1.jpg", "checksum": "abc123", "mimetype": "image/jpeg", "extension": "jpg"},
  "contact": {"id": "g1", "name": "Family group"},
  "from": {"id": "c9", "name": "Maria"},
  "ticket": {"id": "t1", "protocol": "2026112000001"},
  "reactions": [{"id": "r1", "timestamp": "2026-11-20T13:05:00.000Z", "type": "reaction", "text": "👍",
    "isFromMe": true, "isFromBot": false, "userId": "u1", "isRevokedReaction": false}]
}`

// messageConcise is the Concise view of messages list for messageBody.
const messageConcise = `{
  "id": "m1",
  "timestamp": "2026-11-20T13:00:00Z",
  "contact": {
    "id": "g1",
    "name": "Family group"
  },
  "ticket": {
    "id": "t1",
    "protocol": "2026112000001"
  },
  "author": {
    "kind": "contact",
    "id": "c9",
    "name": "Maria"
  },
  "text": "the photo",
  "type": "image",
  "file": {
    "id": "f1",
    "name": "photo.jpg",
    "mimetype": "image/jpeg",
    "extension": "jpg",
    "checksum": "abc123"
  },
  "quoted_message": {
    "id": "m0"
  },
  "reaction_parent_message": null,
  "ack": "read",
  "edited": false,
  "revoked": false,
  "has_reaction": true,
  "location": null,
  "vcards": [],
  "mentions": [
    {
      "id": "c7",
      "name": "Bruno"
    }
  ]
}
`

// messageReactions is what messages get adds to the Concise view.
const messageReactions = `  "reactions": [
    {
      "id": "r1",
      "timestamp": "2026-11-20T13:05:00Z",
      "author": {
        "kind": "user",
        "id": "u1",
        "name": null
      },
      "text": "👍",
      "revoked": false
    }
  ]
}
`

// messageDetailedTail is what the Detailed view prints after the Concise
// fields.
const messageDetailedTail = `  "created_at": "2026-11-20T13:00:01Z",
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
  "obfuscated": false,
  "origin": null,
  "deleted_at": null
}
`

// conciseGet is the Concise view of messages get: messageConcise plus
// reactions.
var conciseGet = strings.TrimSuffix(messageConcise, "\n}\n") + ",\n" + messageReactions

func messageServer(t *testing.T, body string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagePath: {"": body}})
}

func getMessageCmd(t *testing.T, args ...string) (stdout string, srv *testutil.FakeServer) {
	t.Helper()
	srv = messageServer(t, messageBody)
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"messages", "get", "7f8c2b1e-0000-4000-8000-000000006d31"}, args...)...)
	if err != nil {
		t.Fatalf("messages get %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout, srv
}

func TestMessagesGetPrintsTheConciseViewWithReactions(t *testing.T) {
	stdout, _ := getMessageCmd(t)
	if stdout != conciseGet {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, conciseGet)
	}
}

func TestMessagesGetDetailedPrintsEveryField(t *testing.T) {
	stdout, srv := getMessageCmd(t, "--detailed")
	want := strings.TrimSuffix(conciseGet, "\n}\n") + ",\n" + messageDetailedTail
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
	if n := len(srv.RequestedQueries(messagePath)); n != 1 {
		t.Errorf("API calls = %d, want 1: never an extra call for a label", n)
	}
}

func TestMessagesGetNeverPrintsTheRawObjectOrTheSignedURL(t *testing.T) {
	stdout, _ := getMessageCmd(t, "--detailed")
	for _, leak := range []string{"accountId", "acc_should_not_print", "secret_should_not_print", "signed_should_not_print",
		"wa_should_not_print", "publicFilename", "isFromMe", "url"} {
		if strings.Contains(stdout, leak) {
			t.Errorf("stdout contains %q", leak)
		}
	}
}

func TestMessagesGetFieldsPrintsThoseFieldsInSchemaOrder(t *testing.T) {
	stdout, _ := getMessageCmd(t, "--fields", "origin,ack,id")
	want := "{\n  \"id\": \"m1\",\n  \"ack\": \"read\",\n  \"origin\": null\n}\n"
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
}

func TestMessagesGetUsageErrors(t *testing.T) {
	srv := messageServer(t, messageBody)
	for name, args := range map[string][]string{
		"no id":               {},
		"two ids":             {"m1", "m2"},
		"unknown field":       {"m1", "--fields", "nope"},
		"fields and detailed": {"m1", "--fields", "id", "--detailed"},
		"a list flag":         {"m1", "--author", "user"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, envCredentials(srv), append([]string{"messages", "get"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
	if n := len(srv.RequestedQueries(messagePath)); n != 0 {
		t.Errorf("usage errors made %d API calls, want 0", n)
	}
}

// messagesPage1 is the 1st of two pages of the API's message records: the
// message and a reaction to it.
const messagesPage1 = `{"data":[` + messageBody + `,{"id":"m2","timestamp":"2026-11-20T13:06:00.000Z","type":"reaction",` +
	`"text":"❤️","reactionParentMessageId":"m1","isComment":false,"isFromMe":false,"isFromBot":false,"fromId":"c1"}],"lastPage":2}`

// messagesWindow is an absolute Time window, so the output is fixed.
var messagesWindow = []string{"--since", "2026-11-01", "--until", "2026-11-22T00:00:00Z"}

func listMessagesCmd(t *testing.T, srv *testutil.FakeServer, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"messages", "list"}, args...)...)
	if err != nil {
		t.Fatalf("messages list %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

func messagesServer(t *testing.T, pages map[string]string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: pages})
}

// A reaction in a list is a Message of type reaction with its parent; the
// list never prints reactions.
func TestMessagesListPrintsTheEnvelopeWithReactionsAsMessages(t *testing.T) {
	srv := messagesServer(t, map[string]string{"1": messagesPage1})
	got := listMessagesCmd(t, srv, append([]string{"--contact", listContact, "--author", "contact"}, messagesWindow...)...)
	next := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"author":"contact","contact":"` + listContact + `","list":"messages","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	reaction := `{
  "id": "m2",
  "timestamp": "2026-11-20T13:06:00Z",
  "contact": null,
  "ticket": null,
  "author": {
    "kind": "contact",
    "id": "c1",
    "name": null
  },
  "text": "❤️",
  "type": "reaction",
  "file": null,
  "quoted_message": null,
  "reaction_parent_message": {
    "id": "m1"
  },
  "ack": null,
  "edited": false,
  "revoked": false,
  "has_reaction": false,
  "location": null,
  "vcards": [],
  "mentions": []
}`
	want := "{\n  \"items\": [\n    " + indent(strings.TrimSuffix(messageConcise, "\n")) + ",\n    " + indent(reaction) + "\n  ],\n" +
		"  \"next_page_token\": \"" + next + "\",\n" +
		"  \"since\": \"2026-11-01T00:00:00Z\",\n" +
		"  \"until\": \"2026-11-22T00:00:00Z\"\n}\n"
	if got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}
}

func TestMessagesListDetailedAndFields(t *testing.T) {
	srv := messagesServer(t, map[string]string{"1": messagesPage1})
	var detailed struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(listMessagesCmd(t, srv, "--contact", listContact, "--detailed")), &detailed); err != nil {
		t.Fatal(err)
	}
	if _, ok := detailed.Items[0]["reactions"]; ok || len(detailed.Items[0]) != 25 {
		t.Errorf("detailed item has %d keys (reactions: %v), want the 25 of the list's schema", len(detailed.Items[0]), ok)
	}
	got := listMessagesCmd(t, srv, "--contact", listContact, "--fields", "type,id")
	if !strings.Contains(got, "{\n      \"id\": \"m1\",\n      \"type\": \"image\"\n    }") {
		t.Errorf("--fields type,id printed\n%s", got)
	}
}

func TestMessagesListUsageErrors(t *testing.T) {
	tok := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"author":"user","contact":"` + listContact + `","list":"messages","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"neither scope":       {[]string{}, []string{"--contact", "--ticket"}},
		"both scopes":         {[]string{"--contact", listContact, "--ticket", listTicket}, []string{"--contact", "--ticket"}},
		"unknown author":      {[]string{"--contact", listContact, "--author", "digisac"}, []string{"--author", "contact, user, bot"}},
		"another author":      {append([]string{"--contact", listContact, "--author", "bot", "--page-token", tok}, messagesWindow...), []string{"--page-token"}},
		"no author":           {append([]string{"--contact", listContact, "--page-token", tok}, messagesWindow...), []string{"--page-token"}},
		"bad since":           {[]string{"--contact", listContact, "--since", "yesterday"}, []string{"--since"}},
		"negative limit":      {[]string{"--contact", listContact, "--limit", "-1"}, []string{"--limit"}},
		"malformed token":     {[]string{"--contact", listContact, "--page-token", "garbage!"}, []string{"--page-token"}},
		"unknown field":       {[]string{"--contact", listContact, "--fields", "reactions"}, []string{"deleted_at"}},
		"fields and detailed": {[]string{"--contact", listContact, "--fields", "id", "--detailed"}, nil},
		"an argument":         {[]string{"m1", "--contact", listContact}, nil},
		"no --page":           {[]string{"--contact", listContact, "--page", "2"}, nil},
		"no --per-page":       {[]string{"--contact", listContact, "--per-page", "2"}, nil},
		"no --all":            {[]string{"--contact", listContact, "--all"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := messagesServer(t, map[string]string{"1": messagesPage1, "2": messagesPage1})
			got, exit := failure(t, envCredentials(srv), append([]string{"messages", "list"}, tc.args...)...)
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

// A usage error never depends on the environment.
func TestMessagesListUsageErrorsWithoutCredentials(t *testing.T) {
	for name, args := range map[string][]string{
		"neither scope":  {},
		"unknown author": {"--contact", listContact, "--author", "digisac"},
		"bad token":      {"--contact", listContact, "--page-token", "garbage!"},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, append([]string{"messages", "list"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
}

func TestThereIsNoMessageAlias(t *testing.T) {
	got, exit := failure(t, nil, "message", "list", "--contact", listContact)
	if got.Error.Code != "usage_error" || exit != 2 {
		t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
	}
}

func TestAgentHelpForMessagesIsReadOnlyWithExamplesAndGuidance(t *testing.T) {
	for _, verb := range []string{"list", "get"} {
		stdout, _, err := run(t, nil, "", "agent-help", "messages", verb)
		if err != nil {
			t.Fatalf("agent-help messages %s: %v", verb, err)
		}
		for _, want := range []string{"Audience: read-only", "Guidance:\n", "Examples:\n", "mf-digisac messages " + verb} {
			if !strings.Contains(stdout, want) {
				t.Errorf("agent-help messages %s lacks %q:\n%s", verb, want, stdout)
			}
		}
		help, _, err := run(t, nil, "", "messages", verb, "--help")
		if err != nil {
			t.Fatalf("messages %s --help: %v", verb, err)
		}
		if n := strings.Count(help, "\n  # "); n < 1 || n > 3 {
			t.Errorf("messages %s --help has %d examples, want 1 to 3:\n%s", verb, n, help)
		}
	}
	top, _, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if !strings.Contains(top, "\n  messages ") {
		t.Errorf("agent-help does not list messages:\n%s", top)
	}
}

// downloadServer serves message m1 with a File whose signed URL points to
// a fake storage host holding content.
func downloadServer(t *testing.T, content string) (*testutil.FakeServer, *testutil.FileServer) {
	t.Helper()
	files := testutil.NewFakeFileServer(t, content)
	body := fmt.Sprintf(`{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"image","isComment":false,`+
		`"file":{"id":"f1","url":%q,"name":"photo.jpg","publicFilename":"f1.jpg","mimetype":"image/jpeg","extension":"jpg"}}`,
		files.SignedURL())
	return messageServer(t, body), files
}

func download(t *testing.T, srv *testutil.FakeServer, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"messages", "download", "7f8c2b1e-0000-4000-8000-000000006d31"}, args...)...)
	if err != nil {
		t.Fatalf("messages download %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestMessagesDownloadWritesTheFileIntoDir(t *testing.T) {
	srv, files := downloadServer(t, "JPEG bytes")
	dir := t.TempDir()

	stdout := download(t, srv, "--dir", dir)

	path := filepath.Join(dir, "f1.jpg")
	if got := readFile(t, path); got != "JPEG bytes" {
		t.Errorf("file content = %q, want %q", got, "JPEG bytes")
	}
	want := fmt.Sprintf("{\n  \"path\": %q,\n  \"name\": \"f1.jpg\",\n  \"mimetype\": \"image/jpeg\"\n}\n", path)
	if stdout != want {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, want)
	}
	if strings.Contains(stdout, "signature") {
		t.Errorf("stdout = %q, shows the signed URL", stdout)
	}
	if auths := files.Authorizations(); len(auths) != 1 || auths[0] != "" {
		t.Errorf("Authorization headers sent to the signed URL = %q, want one request without one", auths)
	}
}

func TestMessagesDownloadDefaultsToTheCurrentDirectory(t *testing.T) {
	srv, _ := downloadServer(t, "JPEG bytes")
	t.Chdir(t.TempDir())

	stdout := download(t, srv)

	if got := readFile(t, "f1.jpg"); got != "JPEG bytes" {
		t.Errorf("file content = %q, want %q", got, "JPEG bytes")
	}
	if !strings.Contains(stdout, `"path": "f1.jpg"`) {
		t.Errorf("stdout = %q, want path f1.jpg", stdout)
	}
}

func TestMessagesDownloadRefusesAnExistingFileUnlessClobber(t *testing.T) {
	srv, _ := downloadServer(t, "new bytes")
	dir := t.TempDir()
	path := filepath.Join(dir, "f1.jpg")
	if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, exit := failure(t, envCredentials(srv), "messages", "download", "7f8c2b1e-0000-4000-8000-000000006d31", "--dir", dir)
	if got.Error.Code != "file_exists" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want file_exists, 1 (%s)", got.Error.Code, exit, got.Error.Message)
	}
	if !strings.Contains(got.Error.Hint, "--clobber") {
		t.Errorf("hint = %v, want it to name --clobber", got.Error.Hint)
	}
	if content := readFile(t, path); content != "mine" {
		t.Fatalf("file content = %q, want it untouched", content)
	}

	download(t, srv, "--dir", dir, "--clobber")
	if content := readFile(t, path); content != "new bytes" {
		t.Errorf("file content after --clobber = %q, want %q", content, "new bytes")
	}
}

func TestMessagesDownloadOfAMessageWithoutAFileIsNoFile(t *testing.T) {
	srv := messageServer(t, `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"file":null}`)
	dir := t.TempDir()

	got, exit := failure(t, envCredentials(srv), "messages", "download", "7f8c2b1e-0000-4000-8000-000000006d31", "--dir", dir)
	if got.Error.Code != "no_file" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want no_file, 1 (%s)", got.Error.Code, exit, got.Error.Message)
	}
	if n := strings.Count(got.Error.Message, "7f8c2b1e-0000-4000-8000-000000006d31"); n != 1 {
		t.Errorf("message = %q, names the id %d times, want once", got.Error.Message, n)
	}
	assertEmptyDir(t, dir)
}

func TestMessagesDownloadUsageErrors(t *testing.T) {
	srv, files := downloadServer(t, "x")
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][]string{
		"no id":           {},
		"two ids":         {"m1", "m2"},
		"a missing --dir": {"m1", "--dir", filepath.Join(t.TempDir(), "nope")},
		"a --dir file":    {"m1", "--dir", notADir},
		"a view flag":     {"m1", "--detailed"},
	} {
		t.Run(name, func(t *testing.T) {
			// No credentials: a usage error never depends on them.
			got, exit := failure(t, nil, append([]string{"messages", "download"}, args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
	if n := len(srv.RequestedQueries(messagePath)) + len(files.Authorizations()); n != 0 {
		t.Errorf("usage errors made %d calls, want 0", n)
	}
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("dir holds %d entries, want none", len(entries))
	}
}

// A File whose content breaks off mid-way is a network error, and no
// partial file is left behind.
func TestMessagesDownloadThatBreaksOffLeavesNoFile(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("short")) //nolint:errcheck // the client sees the short body either way
	}))
	t.Cleanup(storage.Close)
	srv := messageServer(t, fmt.Sprintf(`{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"image","isComment":false,`+
		`"file":{"id":"f1","url":%q,"publicFilename":"f1.jpg"}}`, storage.URL+"/f1.bin?signature=s"))
	dir := t.TempDir()

	got, exit := failure(t, envCredentials(srv), "messages", "download", "7f8c2b1e-0000-4000-8000-000000006d31", "--dir", dir)
	if got.Error.Code != "network_error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want network_error, 1 (%s)", got.Error.Code, exit, got.Error.Message)
	}
	assertEmptyDir(t, dir)
}

// With --clobber, a download that breaks off mid-way keeps the old file
// as it was and leaves nothing else in --dir: the new content replaces it
// only once it is whole.
func TestMessagesDownloadWithClobberThatBreaksOffKeepsTheOldFile(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("short")) //nolint:errcheck // the client sees the short body either way
	}))
	t.Cleanup(storage.Close)
	srv := messageServer(t, fmt.Sprintf(`{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"image","isComment":false,`+
		`"file":{"id":"f1","url":%q,"publicFilename":"f1.jpg"}}`, storage.URL+"/f1.bin?signature=s"))
	dir := t.TempDir()
	path := filepath.Join(dir, "f1.jpg")
	if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, exit := failure(t, envCredentials(srv), "messages", "download", "7f8c2b1e-0000-4000-8000-000000006d31", "--dir", dir, "--clobber")
	if got.Error.Code != "network_error" || exit != 1 {
		t.Errorf("code = %q, exit = %d, want network_error, 1 (%s)", got.Error.Code, exit, got.Error.Message)
	}
	if content := readFile(t, path); content != "mine" {
		t.Errorf("file content = %q, want the old file intact", content)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("--dir holds %d entries, want only the old file", len(entries))
	}
}

// --clobber replaces a file whose name is near the 255-byte limit of a file
// name: a name that saves without --clobber saves with it too.
func TestMessagesDownloadWithClobberReplacesAFileWithALongName(t *testing.T) {
	name := strings.Repeat("a", 250) + ".jpg"
	files := testutil.NewFakeFileServer(t, "new")
	srv := messageServer(t, fmt.Sprintf(`{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"image","isComment":false,`+
		`"file":{"id":"f1","url":%q,"publicFilename":%q}}`, files.SignedURL(), name))
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}

	download(t, srv, "--dir", dir, "--clobber")
	if content := readFile(t, path); content != "new" {
		t.Errorf("file content = %q, want the new content", content)
	}
}
