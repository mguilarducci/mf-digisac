package activity_test

import (
	"context"
	"encoding/base64"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const messagesPath = "/api/v1/messages"

// The scope ids of the lists, shaped as the API's ids are.
const (
	contactID      = "7f8c2b1e-0000-4000-8000-000000000001"
	otherContactID = "7f8c2b1e-0000-4000-8000-000000000002"
	ticketID       = "7f8c2b1e-0000-4000-8000-000000000003"
)

// commentsPage is a page of the API's message records holding comments
// with these ids.
func commentsPage(lastPage string, ids ...string) string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = `{"id":"` + id + `","timestamp":"2026-11-01T13:00:00.000Z","type":"comment","isComment":true,"userId":"u1"}`
	}
	return `{"data":[` + strings.Join(items, ",") + `],"total":99,"limit":15,"currentPage":1,"lastPage":` + lastPage + `}`
}

// window is an absolute Time window, so its queries are fixed.
var window = activity.ListParams{Since: "2026-11-01", Until: "2026-11-02T12:00:00Z"}

func scoped(p activity.ListParams, contact, ticket string) activity.ListParams {
	if contact != "" {
		p.Contact = &contact
	}
	if ticket != "" {
		p.Ticket = &ticket
	}
	return p
}

func listComments(t *testing.T, pages map[string]string, p activity.ListParams) (paging.Page[activity.Comment], []url.Values, error) {
	t.Helper()
	svc, srv := newService(t, testutil.Routes{messagesPath: pages})
	q, err := p.ResolveComments(time.Now())
	if err != nil {
		return paging.Page[activity.Comment]{}, nil, err
	}
	page, err := svc.ListComments(context.Background(), q)
	return page, srv.RequestedQueries(messagesPath), err
}

func ids(cs []activity.Comment) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out
}

func TestListCommentsReturnsTheCommentModelsAndTheWindow(t *testing.T) {
	page, _, err := listComments(t, map[string]string{"1": commentsPage("2", "k1", "k2")}, scoped(window, contactID, ""))
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	want := activity.Comment{Base: activity.Base{
		ID: "k1", Timestamp: *testutil.At("2026-11-01T13:00:00Z"),
		Author: activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u1")},
	}}
	if !reflect.DeepEqual(page.Items[0], want) {
		t.Errorf("first item =\n%s\nwant\n%s", testutil.Dump(page.Items[0]), testutil.Dump(want))
	}
	if got := ids(page.Items); !reflect.DeepEqual(got, []string{"k1", "k2"}) {
		t.Errorf("ids = %v", got)
	}
	if !reflect.DeepEqual(page.Since, testutil.At("2026-11-01T00:00:00Z")) || !reflect.DeepEqual(page.Until, testutil.At("2026-11-02T12:00:00Z")) {
		t.Errorf("window = %v, %v; want 2026-11-01T00:00:00Z, 2026-11-02T12:00:00Z", page.Since, page.Until)
	}
	if page.Next == "" {
		t.Error("next = \"\", want a token: lastPage is 2")
	}
}

// The comment filter is in the API's where, so pages stay full; the window
// is where[timestamp] and the order is ascending by timestamp.
func TestListCommentsAsksTheAPIForOneScopesCommentsInTheWindow(t *testing.T) {
	base := url.Values{
		"page":       {"1"},
		"include[0]": {"file"}, "include[1]": {"contact"}, "include[2]": {"ticket"},
		"include[3]": {"from"}, "include[4]": {"user"},
		"order[0][0]": {"timestamp"}, "order[0][1]": {"ASC"},
		"where[$or][0][isComment]": {"true"}, "where[$or][1][type]": {"comment"},
		"where[type][$notIn][0]": {"ticket"}, "where[type][$notIn][1]": {"summary"}, "where[type][$notIn][2]": {"bot_action"},
		"where[timestamp][$gte]": {"2026-11-01T00:00:00Z"}, "where[timestamp][$lt]": {"2026-11-02T12:00:00Z"},
	}
	for name, tc := range map[string]struct {
		contact, ticket, key, value string
	}{
		"a contact": {contactID, "", "where[contactId]", contactID},
		"a ticket":  {"", ticketID, "where[ticketId]", ticketID},
	} {
		t.Run(name, func(t *testing.T) {
			_, queries, err := listComments(t, map[string]string{"1": commentsPage("1")}, scoped(window, tc.contact, tc.ticket))
			if err != nil {
				t.Fatalf("ListComments: %v", err)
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

func TestListCommentsOfTheLastPageHasNoNextToken(t *testing.T) {
	for name, page := range map[string]string{
		"lastPage reached":         commentsPage("1", "k1"),
		"no lastPage, a short one": `{"data":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			got, _, err := listComments(t, map[string]string{"1": page}, scoped(window, contactID, ""))
			if err != nil {
				t.Fatalf("ListComments: %v", err)
			}
			if got.Next != "" {
				t.Errorf("next = %q, want \"\"", got.Next)
			}
		})
	}
}

func TestListCommentsResolvesTheDefaultWindowOnceAndFreezesItInTheToken(t *testing.T) {
	before := time.Now().UTC()
	page, _, err := listComments(t, map[string]string{"1": commentsPage("2", "k1")}, activity.ListParams{Contact: new(contactID)})
	after := time.Now().UTC()
	if err != nil {
		t.Fatalf("ListComments: %v", err)
	}
	if page.Until.Before(before) || page.Until.After(after) {
		t.Errorf("until = %v, want now", page.Until)
	}
	if got := page.Until.Sub(*page.Since); got != 24*time.Hour {
		t.Errorf("until - since = %v, want 24h", got)
	}

	// The same call with the token pages the same window, however late.
	_, queries, err := listComments(t, map[string]string{"2": commentsPage("2", "k2")},
		activity.ListParams{Contact: new(contactID), PageToken: page.Next})
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if got, want := queries[0].Get("where[timestamp][$gte]"), page.Since.Format(time.RFC3339Nano); got != want {
		t.Errorf("page 2 since = %s, want the frozen %s", got, want)
	}
	if got, want := queries[0].Get("where[timestamp][$lt]"), page.Until.Format(time.RFC3339Nano); got != want {
		t.Errorf("page 2 until = %s, want the frozen %s", got, want)
	}
}

// The window is resolved only on the first page. A later page uses the
// token's frozen dates, however late it runs: even when the flags, resolved
// again at that time, would make an empty window.
func TestALaterPageKeepsTheTokensWindowEvenWhenItsFlagsNoLongerResolveToOne(t *testing.T) {
	firstAt := time.Date(2026, 11, 30, 12, 30, 0, 0, time.UTC)
	p := activity.ListParams{Contact: new(contactID), Since: "1h", Until: "2026-11-30T12:00:00Z"}
	svc, srv := newService(t, testutil.Routes{messagesPath: {"1": commentsPage("2", "k1"), "2": commentsPage("2", "k2")}})
	q, err := p.ResolveComments(firstAt)
	if err != nil {
		t.Fatalf("Resolve page 1: %v", err)
	}
	first, err := svc.ListComments(context.Background(), q)
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}

	p.PageToken = first.Next
	q, err = p.ResolveComments(firstAt.Add(2 * time.Hour))
	if err != nil {
		t.Fatalf("Resolve page 2, two hours later: %v", err)
	}
	second, err := svc.ListComments(context.Background(), q)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	wantSince, wantUntil := testutil.At("2026-11-30T11:30:00Z"), testutil.At("2026-11-30T12:00:00Z")
	if !reflect.DeepEqual(second.Since, wantSince) || !reflect.DeepEqual(second.Until, wantUntil) {
		t.Errorf("page 2 window = %v, %v; want the frozen %v, %v", second.Since, second.Until, wantSince, wantUntil)
	}
	queries := srv.RequestedQueries(messagesPath)
	if got := queries[1].Get("where[timestamp][$gte]"); got != "2026-11-30T11:30:00Z" {
		t.Errorf("page 2 since = %s, want the frozen 2026-11-30T11:30:00Z", got)
	}
}

func TestResolveRejectsAWindowOrScopeOtherThanTheTokens(t *testing.T) {
	first, _, err := listComments(t, map[string]string{"1": commentsPage("2", "k1")}, scoped(window, contactID, ""))
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	for name, p := range map[string]activity.ListParams{
		"another since":   {Contact: new(contactID), Since: "2026-10-01", Until: window.Until},
		"another until":   {Contact: new(contactID), Since: window.Since, Until: "2026-11-03"},
		"no window flags": {Contact: new(contactID)},
		"another contact": scoped(window, otherContactID, ""),
		"a ticket":        scoped(window, "", ticketID),
		"another limit":   {Contact: new(contactID), Since: window.Since, Until: window.Until, Limit: new(20)},
	} {
		t.Run(name, func(t *testing.T) {
			p.PageToken = first.Next
			if _, err := p.ResolveComments(time.Now()); !errors.Is(err, paging.ErrTokenMismatch) {
				t.Errorf("Resolve = %v, want ErrTokenMismatch", err)
			}
		})
	}
}

func TestResolveRejectsAWindowItCannotRead(t *testing.T) {
	for name, p := range map[string]activity.ListParams{
		"since":             {Contact: new(contactID), Since: "yesterday"},
		"until":             {Contact: new(contactID), Until: "soon"},
		"since after until": {Contact: new(contactID), Since: "2026-11-03", Until: "2026-11-01"},
		// A token never excuses a window flag that cannot be read.
		"with a token": {Contact: new(contactID), Since: "yesterday", PageToken: base64.RawURLEncoding.EncodeToString([]byte(`{"page":2,"per_page":15}`))},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := p.ResolveComments(time.Now()); !errors.Is(err, paging.ErrInvalidWindow) {
				t.Errorf("Resolve = %v, want ErrInvalidWindow", err)
			}
		})
	}
}

func TestResolveRejectsATokenItCannotRead(t *testing.T) {
	if _, err := (activity.ListParams{Contact: new(contactID), PageToken: "garbage!"}).ResolveComments(time.Now()); !errors.Is(err, paging.ErrInvalidToken) {
		t.Errorf("malformed token: %v, want ErrInvalidToken", err)
	}
}

func TestListCommentsOfARecordWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	_, _, err := listComments(t, map[string]string{"1": `{"data":[{"timestamp":"2026-11-20T13:00:00Z","isComment":true}],"lastPage":1}`},
		scoped(window, contactID, ""))
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

func TestResolveRejectsAPageTokenOfAnotherNoun(t *testing.T) {
	first, _, err := listComments(t, map[string]string{"1": commentsPage("2", "k1")}, scoped(window, contactID, ""))
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	p := scoped(window, contactID, "")
	p.PageToken = first.Next
	resolveErr := func(_ any, err error) error { return err }
	for name, resolve := range map[string]func(time.Time) error{
		"events":   func(now time.Time) error { return resolveErr(p.ResolveEvents(now)) },
		"timeline": func(now time.Time) error { return resolveErr(p.ResolveTimeline(now)) },
		"messages": func(now time.Time) error { return resolveErr(activity.MessageListParams{ListParams: p}.Resolve(now)) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := resolve(time.Now()); !errors.Is(err, paging.ErrTokenMismatch) {
				t.Errorf("Resolve = %v, want ErrTokenMismatch", err)
			}
		})
	}
}

// A page token of contacts list holds no Activity noun, so no Activity list
// resumes it.
func TestResolveRejectsAPageTokenOfContactsList(t *testing.T) {
	contacts := paging.Token{Page: 2, Query: paging.Query{PerPage: new(15), Filters: map[string]string{"type": "group"}}}
	p := scoped(window, contactID, "")
	p.PageToken = contacts.String()
	if _, err := p.ResolveComments(time.Now()); !errors.Is(err, paging.ErrTokenMismatch) {
		t.Errorf("ResolveComments = %v, want ErrTokenMismatch", err)
	}
}

// A later page's window is the token's: one whose since is not before its
// until is refused, as the first page's flags would be.
func TestResolveRefusesAResumedWindowThatDoesNotRunForward(t *testing.T) {
	since := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	for name, until := range map[string]time.Time{
		"equal":    since,
		"reversed": since.Add(-time.Hour),
	} {
		tok := paging.Token{Page: 2, Query: paging.Query{Since: &since, Until: &until, Filters: map[string]string{
			"list": "comments", "contact": contactID, "since": paging.DefaultSince, "until": "",
		}}}
		_, err := activity.ListParams{Contact: new(contactID), PageToken: tok.String()}.ResolveComments(time.Now())
		if !errors.Is(err, paging.ErrInvalidToken) {
			t.Errorf("%s: Resolve = %v, want ErrInvalidToken", name, err)
		}
	}
}

// A list is scoped by exactly one non-empty Contact or Ticket id. Every
// noun refuses any other scope before any request, with a *ScopeError
// naming the scopes given; messages reports it before its author filter.
func TestResolveRefusesAnythingButExactlyOneNonEmptyScope(t *testing.T) {
	for name, tc := range map[string]struct {
		contact, ticket *string
		given           []activity.Scope
	}{
		"neither":          {nil, nil, nil},
		"both":             {new(contactID), new(ticketID), []activity.Scope{activity.ScopeContact, activity.ScopeTicket}},
		"both, one empty":  {new(contactID), new(""), []activity.Scope{activity.ScopeContact, activity.ScopeTicket}},
		"an empty contact": {new(""), nil, []activity.Scope{activity.ScopeContact}},
		"an empty ticket":  {nil, new(""), []activity.Scope{activity.ScopeTicket}},
	} {
		p := window
		p.Contact, p.Ticket = tc.contact, tc.ticket
		resolveErr := func(_ any, err error) error { return err }
		for noun, resolve := range map[string]func(time.Time) error{
			"comments": func(now time.Time) error { return resolveErr(p.ResolveComments(now)) },
			"events":   func(now time.Time) error { return resolveErr(p.ResolveEvents(now)) },
			"timeline": func(now time.Time) error { return resolveErr(p.ResolveTimeline(now)) },
			"messages": func(now time.Time) error {
				return resolveErr(activity.MessageListParams{ListParams: p, Author: "digisac"}.Resolve(now))
			},
		} {
			t.Run(name+"/"+noun, func(t *testing.T) {
				err := resolve(time.Now())
				e, ok := errors.AsType[*activity.ScopeError](err)
				if !ok || !errors.Is(err, activity.ErrInvalidScope) {
					t.Fatalf("Resolve = %v, want a *ScopeError that is ErrInvalidScope", err)
				}
				if !reflect.DeepEqual(e.Given, tc.given) {
					t.Errorf("Given = %v, want %v", e.Given, tc.given)
				}
			})
		}
	}
}
