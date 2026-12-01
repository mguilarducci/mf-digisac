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
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// messagesPage is a page of the API's message records holding these
// records, raw.
func messagesPage(lastPage string, records ...string) string {
	return `{"data":[` + strings.Join(records, ",") + `],"lastPage":` + lastPage + `}`
}

func messageRecord(id, extra string) string {
	return `{"id":"` + id + `","timestamp":"2026-11-20T13:00:00.000Z","type":"chat","isComment":false` + extra + `}`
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
	)}, activity.MessageListParams{ListParams: scoped(window, "c1", "")})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	read, reaction := activity.AckRead, activity.MessageTypeReaction
	chat := activity.MessageTypeChat
	want := []activity.Message{
		{
			Base: activity.Base{ID: "m1", Timestamp: *at("2026-11-20T13:00:00Z"),
				Author: activity.Author{Kind: activity.AuthorKindContact, ID: ptr("c1"), Name: ptr("Maria")}},
			Type: &chat, Ack: &read, Edited: ptr(false), Revoked: ptr(false), HasReaction: ptr(false),
			VCards: []string{}, Mentions: []activity.Ref{},
		},
		{
			Base: activity.Base{ID: "m2", Timestamp: *at("2026-11-20T13:00:00Z"), Text: ptr("👍"),
				Author: activity.Author{Kind: activity.AuthorKindUser}},
			Type: &reaction, ReactionParentMessage: &activity.IDRef{ID: "m1"},
			Edited: ptr(false), Revoked: ptr(false), HasReaction: ptr(false), VCards: []string{}, Mentions: []activity.Ref{},
		},
	}
	if !reflect.DeepEqual(page.Items, want) {
		t.Errorf("items =\n%s\nwant\n%s", dump(page.Items), dump(want))
	}
	if !reflect.DeepEqual(page.Since, at("2026-11-01T00:00:00Z")) || !reflect.DeepEqual(page.Until, at("2026-11-02T12:00:00Z")) {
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
		"page": {"1"}, "perPage": {"15"},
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
		"a contact": {"c1", "", "", url.Values{"where[contactId]": {"c1"}}},
		"a ticket":  {"", "t1", "", url.Values{"where[ticketId]": {"t1"}}},
		"by the contact": {"c1", "", activity.AuthorFilterContact, url.Values{
			"where[contactId]": {"c1"}, "where[isFromMe]": {"false"}, "where[isFromBot]": {"false"},
		}},
		"by a user": {"c1", "", activity.AuthorFilterUser, url.Values{
			"where[contactId]": {"c1"}, "where[isFromMe]": {"true"}, "where[isFromBot]": {"false"},
		}},
		"by a bot": {"c1", "", activity.AuthorFilterBot, url.Values{
			"where[contactId]": {"c1"}, "where[isFromBot]": {"true"},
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
	)}, activity.MessageListParams{ListParams: scoped(window, "c1", "")})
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
	)}, activity.MessageListParams{ListParams: scoped(window, "c1", "")})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if page.Items[0].Reactions != nil {
		t.Errorf("reactions = %v, want nil", page.Items[0].Reactions)
	}
}

func TestMessageListResolveRejectsAnInvalidAuthor(t *testing.T) {
	p := activity.MessageListParams{ListParams: scoped(window, "c1", ""), Author: "digisac"}
	_, err := p.Resolve(time.Now())
	if !errors.Is(err, activity.ErrInvalidAuthor) {
		t.Errorf("Resolve = %v, want ErrInvalidAuthor", err)
	}
	// The domain never sees the CLI, so its message names no flag.
	if err != nil && strings.Contains(err.Error(), "--") {
		t.Errorf("Resolve = %q, want a domain message that names no flag", err)
	}
}

func TestMessageListResumesAtThePageItsTokenNamesAndRejectsAnotherAuthor(t *testing.T) {
	p := activity.MessageListParams{ListParams: scoped(window, "c1", ""), Author: activity.AuthorFilterUser}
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
		activity.MessageListParams{ListParams: scoped(window, "c1", "")})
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
