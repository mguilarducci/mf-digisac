package cli

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// timelinePage is a page of the API's message records, oldest first: a
// Message, a Comment, an Event, a Message whose type has the wrong JSON
// type, and a record with a null isComment, which no list keeps.
const timelinePage = `{"data":[
  {"id":"m1","timestamp":"2026-11-20T13:00:00.000Z","type":"chat","isComment":false,"isFromMe":false,"isFromBot":false,"text":"hi","accountId":"acc_should_not_print"},
  {"id":"k1","timestamp":"2026-11-20T13:01:00.000Z","type":"comment","isComment":true,"userId":"u1","text":"note"},
  {"id":"e1","timestamp":"2026-11-20T13:02:00.000Z","type":"summary","text":"sum"},
  {"id":"x1","timestamp":"2026-11-20T13:03:00.000Z","type":7,"isComment":false,"isFromMe":false,"isFromBot":false,"text":"?"},
  {"id":"n1","timestamp":"2026-11-20T13:04:00.000Z","type":"chat","isComment":null,"isFromMe":false,"isFromBot":false,"text":"??"}
],"total":5,"lastPage":2}`

// timelineItems is what timelinePage prints: each item its kind and the
// Concise view of that kind.
const timelineItems = `[
{"kind":"message","message":{"id":"m1","timestamp":"2026-11-20T13:00:00Z","contact":null,"ticket":null,
  "author":{"kind":"contact","id":null,"name":null},"text":"hi","type":"chat","file":null,"quoted_message":null,
  "reaction_parent_message":null,"ack":null,"edited":false,"revoked":false,"has_reaction":false,"location":null,
  "vcards":[],"mentions":[]}},
{"kind":"comment","comment":{"id":"k1","timestamp":"2026-11-20T13:01:00Z","contact":null,"ticket":null,
  "author":{"kind":"user","id":"u1","name":null},"text":"note"}},
{"kind":"event","event":{"id":"e1","timestamp":"2026-11-20T13:02:00Z","contact":null,"ticket":null,
  "author":{"kind":"digisac","id":null,"name":null},"text":"sum","type":"summary","assignment":null}},
{"kind":"message","message":{"id":"x1","timestamp":"2026-11-20T13:03:00Z","contact":null,"ticket":null,
  "author":{"kind":"contact","id":null,"name":null},"text":"?","type":"unknown{7}","file":null,"quoted_message":null,
  "reaction_parent_message":null,"ack":null,"edited":false,"revoked":false,"has_reaction":false,"location":null,
  "vcards":[],"mentions":[]}},
{"kind":"unknown{chat}","activity":{"id":"n1","timestamp":"2026-11-20T13:04:00Z","contact":null,"ticket":null,
  "author":{"kind":"contact","id":null,"name":null},"text":"??"}}
]`

// timelineWindow is an absolute Time window, so the output is fixed.
var timelineWindow = []string{"--since", "2026-11-01", "--until", "2026-11-22T00:00:00Z"}

func timelineServer(t *testing.T, pages map[string]string) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: pages})
}

func listTimeline(t *testing.T, srv *testutil.FakeServer, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, envCredentials(srv), "", append([]string{"timeline", "list"}, args...)...)
	if err != nil {
		t.Fatalf("timeline list %v: %v", args, err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	return stdout
}

func TestTimelineListPrintsEachKindInTimeOrderInTheEnvelope(t *testing.T) {
	srv := timelineServer(t, map[string]string{"1": timelinePage})
	got := listTimeline(t, srv, append([]string{"--contact", "c1"}, timelineWindow...)...)
	next := token(`{"page":2,"per_page":15,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z",` +
		`"filters":{"contact":"c1","list":"timeline","since":"2026-11-01","until":"2026-11-22T00:00:00Z"}}`)
	compact := `{"items":` + timelineItems + `,"next_page_token":"` + next + `",` +
		`"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z"}`
	var want bytes.Buffer
	if err := json.Indent(&want, []byte(strings.ReplaceAll(compact, "\n", "")), "", "  "); err != nil {
		t.Fatal(err)
	}
	want.WriteByte('\n')
	if got != want.String() {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want.String())
	}
	if strings.Contains(got, "acc_should_not_print") {
		t.Error("stdout carries a raw API key")
	}
}

func TestTimelineListAsksTheAPIForOneScopeWithNoTypeFilter(t *testing.T) {
	for name, tc := range map[string]struct {
		flag, key string
	}{
		"contact": {"--contact", "where[contactId]"},
		"ticket":  {"--ticket", "where[ticketId]"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := timelineServer(t, map[string]string{"1": timelinePage})
			listTimeline(t, srv, append([]string{tc.flag, "x1"}, timelineWindow...)...)
			queries := srv.RequestedQueries(messagesPath)
			if len(queries) != 1 {
				t.Fatalf("API calls = %d, want 1", len(queries))
			}
			want := map[string]string{
				tc.key: "x1", "page": "1", "perPage": "15",
				"include[0]": "file", "include[1]": "contact", "include[2]": "ticket", "include[3]": "from", "include[4]": "user",
				"order[0][0]": "timestamp", "order[0][1]": "ASC",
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

// The same call with the page's token reads the next page of the same
// scope and frozen window.
func TestTimelineListPagesWithThePageToken(t *testing.T) {
	srv := timelineServer(t, map[string]string{
		"1": timelinePage,
		"2": `{"data":[{"id":"m9","timestamp":"2026-11-21T08:00:00.000Z","type":"chat","isComment":false}],"total":5,"lastPage":2}`,
	})
	args := append([]string{"--ticket", "t1"}, timelineWindow...)
	var first struct {
		Next string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(listTimeline(t, srv, args...)), &first); err != nil {
		t.Fatal(err)
	}
	var second struct {
		Items []struct {
			Kind    string `json:"kind"`
			Message struct {
				ID string `json:"id"`
			} `json:"message"`
		} `json:"items"`
		Next *string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(listTimeline(t, srv, append(args, "--page-token", first.Next)...)), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].Kind != "message" || second.Items[0].Message.ID != "m9" || second.Next != nil {
		t.Errorf("page 2 = %+v, want message m9 and a null next_page_token", second)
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

func TestTimelineListUsageErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"neither scope":   {[]string{}, []string{"--contact", "--ticket"}},
		"both scopes":     {[]string{"--contact", "c1", "--ticket", "t1"}, []string{"--contact", "--ticket"}},
		"detailed":        {[]string{"--contact", "c1", "--detailed"}, []string{"--detailed"}},
		"fields":          {[]string{"--contact", "c1", "--fields", "id"}, []string{"--fields"}},
		"bad since":       {[]string{"--contact", "c1", "--since", "yesterday"}, []string{"--since"}},
		"malformed token": {[]string{"--contact", "c1", "--page-token", "garbage!"}, []string{"--page-token"}},
		"an argument":     {[]string{"x1", "--contact", "c1"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			srv := timelineServer(t, map[string]string{"1": timelinePage})
			// No credentials: a usage error never depends on them.
			got, exit := failure(t, nil, append([]string{"timeline", "list"}, tc.args...)...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2 (%s)", got.Error.Code, exit, got.Error.Message)
			}
			for _, w := range tc.want {
				if !strings.Contains(got.Error.Message, w) {
					t.Errorf("message = %q, want it to contain %q", got.Error.Message, w)
				}
			}
			if n := len(srv.RequestedQueries(messagesPath)); n != 0 {
				t.Errorf("API calls = %d, want 0", n)
			}
		})
	}
}

func TestTimelineListWithoutCredentialsExits4(t *testing.T) {
	got, exit := failure(t, nil, "timeline", "list", "--contact", "c1")
	if got.Error.Code != "not_authenticated" || exit != 4 {
		t.Errorf("code = %q, exit = %d, want not_authenticated, 4", got.Error.Code, exit)
	}
}

func TestAgentHelpForTimelineIsReadOnlyWithExamplesAndGuidance(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "timeline", "list")
	if err != nil {
		t.Fatalf("agent-help timeline list: %v", err)
	}
	for _, want := range []string{"Audience: read-only", "Examples:\n", "mf-digisac timeline list", "Guidance:\nRead a conversation with `mf-digisac timeline list`"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("agent-help timeline list lacks %q:\n%s", want, stdout)
		}
	}
	help, _, err := run(t, nil, "", "timeline", "list", "--help")
	if err != nil {
		t.Fatalf("timeline list --help: %v", err)
	}
	if n := strings.Count(help, "\n  # "); n < 1 || n > 3 {
		t.Errorf("timeline list --help has %d examples, want 1 to 3:\n%s", n, help)
	}
	if strings.Contains(help, "Guidance") || strings.Contains(help, "      --detailed") || strings.Contains(help, "      --fields") {
		t.Errorf("timeline list --help carries guidance or a view flag:\n%s", help)
	}
	top, _, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if !strings.Contains(top, "\n  timeline ") {
		t.Errorf("agent-help does not list timeline:\n%s", top)
	}
}

// An Activity of no kind, which the domain keeps as a defensive path,
// prints its kind and its base under activity.
func TestTimelineItemOfNoKindPrintsItsBaseUnderActivity(t *testing.T) {
	var b bytes.Buffer
	it := activity.TimelineItem{Kind: "unknown{fax}", Activity: &activity.Base{
		ID: "x1", Timestamp: time.Date(2026, 11, 20, 13, 0, 0, 0, time.UTC), Author: activity.Author{Kind: activity.AuthorKindContact},
	}}
	if err := writeTimelineItem(&b, it); err != nil {
		t.Fatal(err)
	}
	want := `{"kind":"unknown{fax}","activity":{"id":"x1","timestamp":"2026-11-20T13:00:00Z","contact":null,"ticket":null,` +
		`"author":{"kind":"contact","id":null,"name":null},"text":null}}`
	if b.String() != want {
		t.Errorf("item =\n%s\nwant\n%s", b.String(), want)
	}
}

// The item's Kind picks the key and the model: an item whose Kind names a
// model it does not carry is an error, never another kind's key.
func TestTimelineItemWithoutTheModelItsKindNamesIsAnError(t *testing.T) {
	base := activity.Base{ID: "x1"}
	for name, it := range map[string]activity.TimelineItem{
		"message":   {Kind: activity.KindMessage, Comment: &activity.Comment{Base: base}},
		"comment":   {Kind: activity.KindComment, Event: &activity.Event{Base: base}},
		"event":     {Kind: activity.KindEvent, Activity: &base},
		"unknown{}": {Kind: "unknown{fax}", Message: &activity.Message{Base: base}},
	} {
		t.Run(name, func(t *testing.T) {
			var b bytes.Buffer
			if err := writeTimelineItem(&b, it); err == nil {
				t.Errorf("item = %s, want an error", b.String())
			}
		})
	}
}
