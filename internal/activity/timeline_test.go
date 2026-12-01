package activity_test

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// mixedPage is a page of the API's message records, oldest first: a
// Message, a Comment, an Event, a Message of a type the CLI does not know,
// a comment-marked Event, whose type wins, and a Message whose type has the
// wrong JSON type.
const mixedPage = `{"data":[
  {"id":"m1","timestamp":"2026-11-20T13:00:00.000Z","type":"chat","isComment":false,"isFromMe":false,"text":"hi"},
  {"id":"k1","timestamp":"2026-11-20T13:01:00.000Z","type":"chat","isComment":true,"userId":"u1","text":"note"},
  {"id":"e1","timestamp":"2026-11-20T13:02:00.000Z","type":"summary","isComment":false},
  {"id":"m2","timestamp":"2026-11-20T13:03:00.000Z","type":"call_log","isComment":false,"isFromMe":true},
  {"id":"e2","timestamp":"2026-11-20T13:04:00.000Z","type":"bot_action","isComment":true},
  {"id":"m3","timestamp":"2026-11-20T13:05:00.000Z","type":7,"isComment":false}
],"lastPage":1}`

func timeline(t *testing.T, pages map[string]string, p activity.ListParams) (paging.Page[activity.TimelineItem], []url.Values, error) {
	t.Helper()
	svc, srv := newService(t, testutil.Routes{messagesPath: pages})
	q, err := p.ResolveTimeline(time.Now())
	if err != nil {
		return paging.Page[activity.TimelineItem]{}, nil, err
	}
	page, err := svc.Timeline(context.Background(), q)
	return page, srv.RequestedQueries(messagesPath), err
}

// itemID is the id of the item's one model, and whether exactly one is set.
func itemID(it activity.TimelineItem) (string, bool) {
	var ids []string
	if it.Message != nil {
		ids = append(ids, it.Message.ID)
	}
	if it.Comment != nil {
		ids = append(ids, it.Comment.ID)
	}
	if it.Event != nil {
		ids = append(ids, it.Event.ID)
	}
	if it.Activity != nil {
		ids = append(ids, it.Activity.ID)
	}
	if len(ids) != 1 {
		return "", false
	}
	return ids[0], true
}

func TestTimelineClassifiesEachRecordInTheAPIsOrder(t *testing.T) {
	page, _, err := timeline(t, map[string]string{"1": mixedPage}, scoped(window, "c1", ""))
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	want := []struct {
		id   string
		kind activity.Kind
	}{
		{"m1", activity.KindMessage},
		{"k1", activity.KindComment},
		{"e1", activity.KindEvent},
		{"m2", activity.KindMessage},
		{"e2", activity.KindEvent},
		{"m3", activity.KindMessage},
	}
	if len(page.Items) != len(want) {
		t.Fatalf("items = %d, want %d", len(page.Items), len(want))
	}
	for i, w := range want {
		it := page.Items[i]
		id, one := itemID(it)
		if !one || id != w.id || it.Kind != w.kind {
			t.Errorf("item %d = %s %q (one model: %v), want %s %q", i, it.Kind, id, one, w.kind, w.id)
		}
	}
	if m := page.Items[3].Message; m.Type == nil || *m.Type != "unknown{call_log}" {
		t.Errorf("m2 type = %v, want unknown{call_log}", m.Type)
	}
	if m := page.Items[5].Message; m.Type != nil {
		t.Errorf("m3 type = %q, want null: a wrong-typed enum prints null", *m.Type)
	}
}

// The Timeline has no type filter: one API call per page, every record of
// the scope in the window.
func TestTimelineAsksTheAPIForEveryRecordOfOneScopeInTheWindow(t *testing.T) {
	base := url.Values{
		"page": {"1"}, "perPage": {"15"},
		"include[0]": {"file"}, "include[1]": {"contact"}, "include[2]": {"ticket"},
		"include[3]": {"from"}, "include[4]": {"user"},
		"order[0][0]": {"timestamp"}, "order[0][1]": {"ASC"},
		"where[timestamp][$gte]": {"2026-11-01T00:00:00Z"}, "where[timestamp][$lt]": {"2026-11-02T12:00:00Z"},
	}
	for name, tc := range map[string]struct {
		contact, ticket, key, value string
	}{
		"a contact": {"c1", "", "where[contactId]", "c1"},
		"a ticket":  {"", "t1", "where[ticketId]", "t1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, queries, err := timeline(t, map[string]string{"1": mixedPage}, scoped(window, tc.contact, tc.ticket))
			if err != nil {
				t.Fatalf("Timeline: %v", err)
			}
			want := url.Values{tc.key: {tc.value}}
			for k, v := range base {
				want[k] = v
			}
			if !reflect.DeepEqual(queries, []url.Values{want}) {
				t.Errorf("queries =\n%v\nwant\n%v", queries, []url.Values{want})
			}
		})
	}
}

func TestTimelineOfARecordWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	_, _, err := timeline(t, map[string]string{"1": `{"data":[{"timestamp":"2026-11-20T13:00:00Z","type":"chat"}],"lastPage":1}`},
		scoped(window, "c1", ""))
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

// The token round trip: the next page reads the same scope and frozen
// window, one call per page.
func TestTimelinePagesWithTheToken(t *testing.T) {
	svc, srv := newService(t, testutil.Routes{messagesPath: {"1": commentsPage("2", "k1"), "2": commentsPage("2", "k2")}})
	p := scoped(window, "", "t1")
	p.Limit = 1
	q, err := p.ResolveTimeline(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.Timeline(context.Background(), q)
	if err != nil || first.Next == "" {
		t.Fatalf("page 1 = %+v, %v; want a next token", first, err)
	}
	p.PageToken = first.Next
	if q, err = p.ResolveTimeline(time.Now()); err != nil {
		t.Fatal(err)
	}
	second, err := svc.Timeline(context.Background(), q)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if id, _ := itemID(second.Items[0]); id != "k2" || second.Next != "" {
		t.Errorf("page 2 = %s, next %q; want k2 and no next", id, second.Next)
	}
	queries := srv.RequestedQueries(messagesPath)
	if got := testutil.PageNumbers(queries); !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Errorf("pages = %v, want [1 2]", got)
	}
	for _, k := range []string{"where[ticketId]", "where[timestamp][$gte]", "where[timestamp][$lt]", "perPage"} {
		if queries[0].Get(k) != queries[1].Get(k) {
			t.Errorf("page 2 %s = %q, want page 1's %q", k, queries[1].Get(k), queries[0].Get(k))
		}
	}
}

// messages get agrees with the Timeline: a record whose type has the
// wrong JSON type is a Message, its type unknown{<raw>}.
// A type of the wrong JSON type prints null, like every other enum:
// unknown{<raw>} is only for a well-typed value the CLI does not know. The
// record is still a Message.
func TestGetMessageOfAWrongTypedTypeIsAMessageOfANullType(t *testing.T) {
	svc, _ := newService(t, testutil.Routes{"/api/v1/messages/x1": {"": `{"id":"x1","timestamp":"2026-11-20T13:00:00Z","type":7,"isComment":false}`}})
	m, err := svc.GetMessage(context.Background(), "x1")
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if m.Type != nil {
		t.Errorf("type = %q, want null", *m.Type)
	}
}

// The API leaves a false flag out, so a record without isComment is a
// Message on the Timeline; only an explicit null makes its kind unknown.
func TestTimelineReadsAnAbsentIsCommentAsFalse(t *testing.T) {
	page, _, err := timeline(t, map[string]string{"1": `{"data":[
  {"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat"},
  {"id":"m2","timestamp":"2026-11-20T13:01:00Z","type":"chat","isComment":null}
],"lastPage":1}`}, scoped(window, "c1", ""))
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("Timeline = %v, %v; want two items", page.Items, err)
	}
	if got := page.Items[0].Kind; got != activity.KindMessage {
		t.Errorf("isComment absent: kind = %q, want message", got)
	}
	if got := page.Items[1].Kind; got != "unknown{chat}" {
		t.Errorf("isComment null: kind = %q, want unknown{chat}", got)
	}
}

// A record of no kind whose type has the wrong JSON type is unknown{}, as
// one with no type: unknown{<raw>} names only a well-typed raw type.
func TestTimelineItemOfNoKindWithAWrongTypedTypeIsUnknownWithoutARawType(t *testing.T) {
	page, _, err := timeline(t, map[string]string{"1": `{"data":[{"id":"x1","timestamp":"2026-11-20T13:00:00Z","type":7,"isComment":null}],"lastPage":1}`}, scoped(window, "c1", ""))
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("Timeline = %v, %v; want one item", page.Items, err)
	}
	if got := page.Items[0].Kind; got != "unknown{}" {
		t.Errorf("kind = %q, want unknown{}", got)
	}
}
