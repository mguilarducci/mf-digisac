package activity_test

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/schema"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// messagesPage is a page of the API's message records holding these
// records, raw.
func messagesPage(lastPage string, records ...string) string {
	return `{"data":[` + strings.Join(records, ",") + `],"lastPage":` + lastPage + `}`
}

func messageRecord(id, extra string) string {
	return `{"id":"` + id + `","timestamp":"2026-11-20T13:00:00.000Z","type":"chat","isComment":false,"isFromMe":false,"isFromBot":false` + extra + `}`
}

func listMessages(t *testing.T, pages map[string]string, p activity.MessageListParams) (paging.Page[activity.Message], []url.Values, error) {
	t.Helper()
	svc, srv := newService(t, testutil.Routes{messagesPath: pages})
	q, err := p.Resolve(time.Now())
	if err != nil {
		return paging.Page[activity.Message]{}, nil, err
	}
	page, err := svc.ListMessages(context.Background(), q)
	return page, srv.RequestedQueries(messagesPath), err
}

func messageIDs(ms []activity.Message) []string {
	out := []string{}
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return out
}

func TestListMessagesReturnsTheMessageModelsInTheAPIsOrderAndTheWindow(t *testing.T) {
	page, _, err := listMessages(t, map[string]string{"1": messagesPage("2",
		messageRecord("m1", `,"isFromMe":false,"fromId":"c1","from":{"id":"c1","name":"Maria"},"data":{"ack":3}`),
		messageRecord("m2", `,"type":"reaction","text":"👍","reactionParentMessageId":"m1","isFromMe":true,"isFromBot":false`),
	)}, activity.MessageListParams{ListParams: scoped(window, contactID, "")})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	read, reaction := activity.AckRead, activity.MessageTypeReaction
	chat := activity.MessageTypeChat
	want := []activity.Message{
		{
			Base: activity.Base{ID: "m1", Timestamp: *testutil.At("2026-11-20T13:00:00Z"),
				Author: activity.Author{Kind: activity.AuthorKindContact, ID: testutil.Ptr("c1"), Name: testutil.Ptr("Maria")}},
			Type: &chat, Ack: &read, Edited: testutil.Ptr(false), Revoked: testutil.Ptr(false), HasReaction: testutil.Ptr(false),
			VCards: []string{}, Mentions: []schema.Ref{},
		},
		{
			Base: activity.Base{ID: "m2", Timestamp: *testutil.At("2026-11-20T13:00:00Z"), Text: testutil.Ptr("👍"),
				Author: activity.Author{Kind: activity.AuthorKindUser}},
			Type: &reaction, ReactionParentMessage: &schema.MessageRef{ID: "m1"},
			Edited: testutil.Ptr(false), Revoked: testutil.Ptr(false), HasReaction: testutil.Ptr(false), VCards: []string{}, Mentions: []schema.Ref{},
		},
	}
	if !reflect.DeepEqual(page.Items, want) {
		t.Errorf("items =\n%s\nwant\n%s", testutil.Dump(page.Items), testutil.Dump(want))
	}
	if !reflect.DeepEqual(page.Since, testutil.At("2026-11-01T00:00:00Z")) || !reflect.DeepEqual(page.Until, testutil.At("2026-11-02T12:00:00Z")) {
		t.Errorf("window = %v, %v", page.Since, page.Until)
	}
	if page.Next == "" {
		t.Error("next = \"\", want a token: lastPage is 2")
	}
}

// The Message filter is in the API's where, so pages stay full: neither a
// Comment nor an Event, so a type the CLI does not know still lists.
func TestListMessagesAsksTheAPIForOneScopesMessagesInTheWindow(t *testing.T) {
	base := url.Values{
		"page":       {"1"},
		"include[0]": {"file"}, "include[1]": {"contact"}, "include[2]": {"ticket"},
		"include[3]": {"from"}, "include[4]": {"user"},
		"order[0][0]": {"timestamp"}, "order[0][1]": {"ASC"},
		"where[isComment]":       {"false"},
		"where[type][$notIn][0]": {"comment"}, "where[type][$notIn][1]": {"ticket"},
		"where[type][$notIn][2]": {"summary"}, "where[type][$notIn][3]": {"bot_action"},
		"where[timestamp][$gte]": {"2026-11-01T00:00:00Z"}, "where[timestamp][$lt]": {"2026-11-02T12:00:00Z"},
	}
	for name, tc := range map[string]struct {
		contact, ticket string
		author          activity.AuthorFilter
		extra           url.Values
	}{
		"a contact": {contactID, "", "", url.Values{"where[contactId]": {contactID}}},
		"a ticket":  {"", ticketID, "", url.Values{"where[ticketId]": {ticketID}}},
		"by the contact": {contactID, "", activity.AuthorFilterContact, url.Values{
			"where[contactId]": {contactID}, "where[isFromMe]": {"false"}, "where[isFromBot]": {"false"},
		}},
		"by a user": {contactID, "", activity.AuthorFilterUser, url.Values{
			"where[contactId]": {contactID}, "where[isFromMe]": {"true"}, "where[isFromBot]": {"false"},
		}},
		"by a bot": {contactID, "", activity.AuthorFilterBot, url.Values{
			"where[contactId]": {contactID}, "where[isFromBot]": {"true"},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			p := activity.MessageListParams{ListParams: scoped(window, tc.contact, tc.ticket), Author: tc.author}
			_, queries, err := listMessages(t, map[string]string{"1": messagesPage("1")}, p)
			if err != nil {
				t.Fatalf("ListMessages: %v", err)
			}
			want := url.Values{}
			for k, v := range base {
				want[k] = v
			}
			for k, v := range tc.extra {
				want[k] = v
			}
			if !reflect.DeepEqual(queries, []url.Values{want}) {
				t.Errorf("queries =\n%v\nwant\n%v", queries, []url.Values{want})
			}
		})
	}
}

func TestListMessagesPrintsAnUnknownTypeAndTheRestOfThePage(t *testing.T) {
	page, _, err := listMessages(t, map[string]string{"1": messagesPage("1",
		messageRecord("m1", `,"type":"call_log"`), messageRecord("m2", ""),
	)}, activity.MessageListParams{ListParams: scoped(window, contactID, "")})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if got := messageIDs(page.Items); !reflect.DeepEqual(got, []string{"m1", "m2"}) {
		t.Fatalf("ids = %v", got)
	}
	if *page.Items[0].Type != "unknown{call_log}" {
		t.Errorf("type = %s, want unknown{call_log}", *page.Items[0].Type)
	}
}

func TestListMessagesNeverReadsReactions(t *testing.T) {
	page, _, err := listMessages(t, map[string]string{"1": messagesPage("1",
		messageRecord("m1", `,"reactions":[{"id":"r1","timestamp":"2026-11-20T13:00:00Z"}]`),
	)}, activity.MessageListParams{ListParams: scoped(window, contactID, "")})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if page.Items[0].Reactions != nil {
		t.Errorf("reactions = %v, want nil", page.Items[0].Reactions)
	}
}

func TestMessageListResumesAtThePageItsTokenNamesAndRejectsAnotherAuthor(t *testing.T) {
	p := activity.MessageListParams{ListParams: scoped(window, contactID, ""), Author: activity.AuthorFilterUser}
	first, _, err := listMessages(t, map[string]string{"1": messagesPage("2", messageRecord("m1", ""))}, p)
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	p.PageToken = first.Next
	second, queries, err := listMessages(t, map[string]string{"2": messagesPage("2", messageRecord("m2", ""))}, p)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if got := messageIDs(second.Items); !reflect.DeepEqual(got, []string{"m2"}) || queries[0].Get("where[isFromMe]") != "true" {
		t.Errorf("page 2 ids = %v, query = %v", got, queries[0])
	}
	if second.Next != "" {
		t.Errorf("next = %q, want \"\" on the last page", second.Next)
	}
	for name, author := range map[string]activity.AuthorFilter{"another author": activity.AuthorFilterBot, "no author": ""} {
		t.Run(name, func(t *testing.T) {
			p := p
			p.Author = author
			if _, err := p.Resolve(time.Now()); !errors.Is(err, paging.ErrTokenMismatch) {
				t.Errorf("Resolve = %v, want ErrTokenMismatch", err)
			}
		})
	}
}

func TestListMessagesOfARecordWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	_, _, err := listMessages(t, map[string]string{"1": messagesPage("1", `{"timestamp":"2026-11-20T13:00:00Z","type":"chat"}`)},
		activity.MessageListParams{ListParams: scoped(window, contactID, "")})
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

func TestAuthorFilterIsNotAuthorKind(t *testing.T) {
	want := []activity.AuthorFilter{activity.AuthorFilterContact, activity.AuthorFilterUser, activity.AuthorFilterBot}
	if got := activity.ValidAuthorFilters(); !reflect.DeepEqual(got, want) {
		t.Errorf("ValidAuthorFilters() = %v, want %v", got, want)
	}
	if activity.AuthorFilter("digisac").IsValid() {
		t.Error("digisac is a valid AuthorFilter; it is only an AuthorKind")
	}
}

// An author filter that is no AuthorFilter is refused before any request,
// with an *AuthorError holding the value given. An empty one is every
// author.
func TestMessageListRefusesAnAuthorThatIsNoAuthorFilter(t *testing.T) {
	for _, author := range []activity.AuthorFilter{"digisac", "Bot", " user"} {
		p := activity.MessageListParams{ListParams: scoped(window, contactID, ""), Author: author}
		_, err := p.Resolve(time.Now())
		e, ok := errors.AsType[*activity.AuthorError](err)
		if !ok || !errors.Is(err, activity.ErrInvalidAuthor) {
			t.Fatalf("%q: Resolve = %v, want an *AuthorError that is ErrInvalidAuthor", author, err)
		}
		if e.Value != author {
			t.Errorf("Value = %q, want %q", e.Value, author)
		}
	}
	if _, err := (activity.MessageListParams{ListParams: scoped(window, contactID, "")}).Resolve(time.Now()); err != nil {
		t.Errorf("no author: Resolve = %v, want nil", err)
	}
}
