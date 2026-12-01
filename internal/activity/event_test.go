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
	"github.com/mguilarducci/mf-digisac/internal/schema"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const eventPath = "/api/v1/messages/7f8c2b1e-0000-4000-8000-000000006531"

// fullTransfer is a wire ticket record of a transfer with every key the CLI
// reads set, plus keys it leaves out on purpose.
const fullTransfer = `{
  "id": "e1",
  "timestamp": "2026-11-20T10:00:00.000-03:00",
  "type": "ticket",
  "isComment": false,
  "isFromMe": true,
  "origin": "ticket",
  "sent": false,
  "text": null,
  "contactId": "c1",
  "ticketId": "t1",
  "userId": "u1",
  "serviceId": "s1",
  "ticketUserId": "u2",
  "ticketDepartmentId": "d2",
  "accountId": "acc_should_not_print",
  "createdAt": "2026-11-20T13:00:01.000Z",
  "updatedAt": "2026-11-20T13:00:02.000Z",
  "data": {
    "ticketOpen": false,
    "ticketTransfer": true,
    "ticketClose": false,
    "ticketTransferSnapshot": {
      "byUserId": "u1",
      "comments": "Billing question",
      "createdAt": "2026-11-20T13:00:00.000Z",
      "fromDepartmentId": "d1",
      "fromDistribution": false,
      "fromUserId": "u1",
      "toDepartmentId": "d2",
      "toUserId": "u2"
    }
  },
  "contact": {"id": "c1", "name": "Maria"},
  "ticket": {"id": "t1", "protocol": "2026112000001"},
  "user": {"id": "u1", "name": "Ada Lovelace"}
}`

func getEvent(t *testing.T, body string) (activity.Event, error) {
	t.Helper()
	svc, _ := newService(t, testutil.Routes{eventPath: {"": body}})
	return svc.GetEvent(context.Background(), "7f8c2b1e-0000-4000-8000-000000006531")
}

func TestGetEventReturnsTheEventModel(t *testing.T) {
	got, err := getEvent(t, fullTransfer)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	want := activity.Event{
		Base: activity.Base{
			ID:               "e1",
			Timestamp:        *testutil.At("2026-11-20T13:00:00Z"),
			Contact:          &schema.Ref{ID: "c1", Name: testutil.Ptr("Maria")},
			Ticket:           &schema.TicketRef{ID: "t1", Protocol: testutil.Ptr("2026112000001")},
			Author:           activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u1"), Name: testutil.Ptr("Ada Lovelace")},
			Text:             testutil.Ptr("Billing question"),
			CreatedAt:        testutil.At("2026-11-20T13:00:01Z"),
			UpdatedAt:        testutil.At("2026-11-20T13:00:02Z"),
			Service:          &schema.Ref{ID: "s1"},
			TicketUser:       &schema.Ref{ID: "u2"},
			TicketDepartment: &schema.Ref{ID: "d2"},
		},
		Type: activity.EventTypeTicketTransfer,
		Assignment: &activity.Assignment{
			From: activity.Party{User: &schema.Ref{ID: "u1"}, Department: &schema.Ref{ID: "d1"}},
			To:   activity.Party{User: &schema.Ref{ID: "u2"}, Department: &schema.Ref{ID: "d2"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("event =\n%s\nwant\n%s", testutil.Dump(got), testutil.Dump(want))
	}
}

// ticketRecord is a ticket record with these data keys.
func ticketRecord(data string) string {
	return `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","isComment":false,"userId":"u1",` +
		`"user":{"id":"u1","name":"Ada"},"data":` + data + `}`
}

const snapshotByU1 = `"ticketTransferSnapshot":{"byUserId":"u1","fromDistribution":false}`

// A ticket record is ticket_open, ticket_transfer or ticket_close by the one
// data flag it sets; summary and bot_action are the API's own types.
func TestGetEventTellsEachEventType(t *testing.T) {
	for want, body := range map[activity.EventType]string{
		activity.EventTypeTicketOpen:     ticketRecord(`{"ticketOpen":true,"ticketTransfer":false,"ticketClose":false,` + snapshotByU1 + `}`),
		activity.EventTypeTicketTransfer: ticketRecord(`{"ticketOpen":false,"ticketTransfer":true,"ticketClose":false,` + snapshotByU1 + `}`),
		activity.EventTypeTicketClose:    ticketRecord(`{"ticketOpen":false,"ticketTransfer":false,"ticketClose":true,` + snapshotByU1 + `}`),
		activity.EventTypeSummary:        `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","text":"The customer asked for a refund"}`,
		activity.EventTypeBotAction:      `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"bot_action","isFromBot":true}`,
	} {
		t.Run(string(want), func(t *testing.T) {
			got, err := getEvent(t, body)
			if err != nil {
				t.Fatalf("GetEvent: %v", err)
			}
			if got.Type != want {
				t.Errorf("type = %q, want %q", got.Type, want)
			}
		})
	}
}

// A ticket record that sets no flag, or more than one, is an Event whose
// type prints as unknown{ticket}; the rest prints as usual.
func TestGetEventOfAnUnknownTicketShapePrintsTheTypeAsUnknown(t *testing.T) {
	for name, data := range map[string]string{
		"no flag":        `{}`,
		"two flags":      `{"ticketOpen":true,"ticketClose":true}`,
		"no data at all": `null`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getEvent(t, ticketRecord(data))
			if err != nil {
				t.Fatalf("GetEvent: %v", err)
			}
			if got.Type != "unknown{ticket}" {
				t.Errorf("type = %q, want unknown{ticket}", got.Type)
			}
			if got.ID != "e1" {
				t.Errorf("id = %q, want e1", got.ID)
			}
		})
	}
}

func TestGetEventsAuthorIsTheActingUserDigisacOrTheBot(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want activity.Author
	}{
		"a User acted, the record's own User": {
			ticketRecord(`{"ticketTransfer":true,` + snapshotByU1 + `}`),
			activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u1"), Name: testutil.Ptr("Ada")},
		},
		"a User acted, not the record's User": {
			ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":{"byUserId":"u9"}}`),
			activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u9")},
		},
		"the automatic distribution": {
			ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":{"byUserId":"u1","fromDistribution":true}}`),
			activity.Author{Kind: activity.AuthorKindDigisac},
		},
		"a snapshot without an acting User, the record's User": {
			ticketRecord(`{"ticketOpen":true,"ticketTransferSnapshot":{"byUserId":null}}`),
			activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u1"), Name: testutil.Ptr("Ada")},
		},
		"no snapshot, the record's User": {
			ticketRecord(`{"ticketClose":true}`),
			activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u1"), Name: testutil.Ptr("Ada")},
		},
		"no User at all": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","data":{"ticketOpen":true,"ticketTransferSnapshot":{"byUserId":null}}}`,
			activity.Author{Kind: activity.AuthorKindDigisac},
		},
		"no snapshot and no User": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","data":{"ticketClose":true}}`,
			activity.Author{Kind: activity.AuthorKindDigisac},
		},
		"a summary": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","userId":"u1","user":{"id":"u1","name":"Ada"}}`,
			activity.Author{Kind: activity.AuthorKindDigisac},
		},
		"a bot step": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"bot_action","isFromBot":true,"userId":"u1"}`,
			activity.Author{Kind: activity.AuthorKindBot},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getEvent(t, tc.body)
			if err != nil {
				t.Fatalf("GetEvent: %v", err)
			}
			if !reflect.DeepEqual(got.Author, tc.want) {
				t.Errorf("author = %s, want %s", testutil.Dump(got.Author), testutil.Dump(tc.want))
			}
		})
	}
}

// text is the transfer comment of a ticket record, else the record's own
// text, and the text of a summary.
func TestGetEventsTextIsTheTransferCommentOrTheRecordsText(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want *string
	}{
		"a transfer comment": {
			ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":{"byUserId":"u1","comments":"Billing question"}}`),
			testutil.Ptr("Billing question"),
		},
		"a ticket record without a comment keeps its own text": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","text":"Closed by phone",` +
				`"data":{"ticketClose":true,"ticketTransferSnapshot":{"comments":null}}}`,
			testutil.Ptr("Closed by phone"),
		},
		"a ticket record without a snapshot keeps its own text": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","text":"Opened by phone","data":{"ticketOpen":true}}`,
			testutil.Ptr("Opened by phone"),
		},
		"a ticket record with neither": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","text":null,"data":{"ticketClose":true}}`,
			nil,
		},
		"a summary": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","text":"The customer asked for a refund"}`,
			testutil.Ptr("The customer asked for a refund"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getEvent(t, tc.body)
			if err != nil {
				t.Fatalf("GetEvent: %v", err)
			}
			if !reflect.DeepEqual(got.Text, tc.want) {
				t.Errorf("text = %s, want %s", testutil.Dump(got.Text), testutil.Dump(tc.want))
			}
		})
	}
}

func TestGetEventsAssignmentIsTheSnapshotOrNull(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want *activity.Assignment
	}{
		"an open to a Department": {
			ticketRecord(`{"ticketOpen":true,"ticketTransferSnapshot":{"fromUserId":null,"fromDepartmentId":null,"toDepartmentId":"d1","toUserId":null}}`),
			&activity.Assignment{To: activity.Party{Department: &schema.Ref{ID: "d1"}}},
		},
		"a ticket record without a snapshot": {ticketRecord(`{"ticketClose":true}`), nil},
		"a malformed snapshot":               {ticketRecord(`{"ticketClose":true,"ticketTransferSnapshot":"odd"}`), nil},
		"a summary": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","data":{"ticketTransferSnapshot":{"toUserId":"u1"}}}`,
			nil,
		},
		"a bot step": {`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"bot_action"}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getEvent(t, tc.body)
			if err != nil {
				t.Fatalf("GetEvent: %v", err)
			}
			if !reflect.DeepEqual(got.Assignment, tc.want) {
				t.Errorf("assignment = %s, want %s", testutil.Dump(got.Assignment), testutil.Dump(tc.want))
			}
		})
	}
}

func TestGetEventOfAnotherKindOfRecordIsNotFound(t *testing.T) {
	for name, body := range map[string]string{
		"a message":       `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"text":"hi"}`,
		"a comment":       `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":true}`,
		"a comment type":  `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"comment"}`,
		"no type":         `{"id":"e1","timestamp":"2026-11-20T13:00:00Z"}`,
		"an unknown type": `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"call_log"}`,
		"an empty 200":    ``,
		"a JSON null":     `null`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := getEvent(t, body)
			if !errors.Is(err, digisac.ErrNotFound) {
				t.Errorf("err = %v, want it to wrap ErrNotFound", err)
			}
		})
	}
}

func TestGetEventWithoutAUsableIDOrTimestampIsAnUnexpectedResponse(t *testing.T) {
	for name, body := range map[string]string{
		"no id":                `{"timestamp":"2026-11-20T13:00:00Z","type":"summary"}`,
		"unparsable timestamp": `{"id":"e1","timestamp":"yesterday","type":"summary"}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := getEvent(t, body)
			if !errors.Is(err, digisac.ErrUnexpectedResponse) {
				t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
			}
		})
	}
}

func TestGetEventPrintsAMalformedOptionalValueAsNullAndTheRestAsUsual(t *testing.T) {
	got, err := getEvent(t, ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":`+
		`{"byUserId":7,"comments":{"odd":1},"fromUserId":"u1","toDepartmentId":["d2"]}}`))
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	want := activity.Event{
		Base: activity.Base{
			ID: "e1", Timestamp: *testutil.At("2026-11-20T13:00:00Z"),
			// A malformed byUserId is absent: the record's User acted.
			Author: activity.Author{Kind: activity.AuthorKindUser, ID: testutil.Ptr("u1"), Name: testutil.Ptr("Ada")},
		},
		Type:       activity.EventTypeTicketTransfer,
		Assignment: &activity.Assignment{From: activity.Party{User: &schema.Ref{ID: "u1"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("event =\n%s\nwant\n%s", testutil.Dump(got), testutil.Dump(want))
	}
}

func listEvents(t *testing.T, pages map[string]string, p activity.ListParams) (paging.Page[activity.Event], []url.Values, error) {
	t.Helper()
	svc, srv := newService(t, testutil.Routes{messagesPath: pages})
	q, err := p.ResolveEvents(time.Now())
	if err != nil {
		return paging.Page[activity.Event]{}, nil, err
	}
	page, err := svc.ListEvents(context.Background(), q)
	return page, srv.RequestedQueries(messagesPath), err
}

func TestListEventsReturnsTheEventModelsAndTheWindow(t *testing.T) {
	body := `{"data":[` + fullTransfer + `,{"id":"e2","timestamp":"2026-11-20T14:00:00Z","type":"summary","text":"Refund"}],"lastPage":2}`
	page, _, err := listEvents(t, map[string]string{"1": body}, scoped(window, contactID, ""))
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("items = %s, want 2", testutil.Dump(page.Items))
	}
	if got := page.Items[0]; got.Type != activity.EventTypeTicketTransfer || got.Assignment == nil || !reflect.DeepEqual(got.Text, testutil.Ptr("Billing question")) {
		t.Errorf("first item = %s, want the transfer", testutil.Dump(got))
	}
	want := activity.Event{
		Base: activity.Base{ID: "e2", Timestamp: *testutil.At("2026-11-20T14:00:00Z"), Author: activity.Author{Kind: activity.AuthorKindDigisac}, Text: testutil.Ptr("Refund")},
		Type: activity.EventTypeSummary,
	}
	if !reflect.DeepEqual(page.Items[1], want) {
		t.Errorf("second item =\n%s\nwant\n%s", testutil.Dump(page.Items[1]), testutil.Dump(want))
	}
	if !reflect.DeepEqual(page.Since, testutil.At("2026-11-01T00:00:00Z")) || !reflect.DeepEqual(page.Until, testutil.At("2026-11-02T12:00:00Z")) {
		t.Errorf("window = %v, %v", page.Since, page.Until)
	}
	if page.Next == "" {
		t.Error("next = \"\", want a token: lastPage is 2")
	}
}

// The Event filter is in the API's where, so pages stay full.
func TestListEventsAsksTheAPIForOneScopesEventsInTheWindow(t *testing.T) {
	base := url.Values{
		"page": {"1"}, "perPage": {"15"},
		"include[0]": {"file"}, "include[1]": {"contact"}, "include[2]": {"ticket"},
		"include[3]": {"from"}, "include[4]": {"user"},
		"order[0][0]": {"timestamp"}, "order[0][1]": {"ASC"},
		"where[type][$in][0]": {"ticket"}, "where[type][$in][1]": {"summary"}, "where[type][$in][2]": {"bot_action"},
		"where[timestamp][$gte]": {"2026-11-01T00:00:00Z"}, "where[timestamp][$lt]": {"2026-11-02T12:00:00Z"},
	}
	for name, tc := range map[string]struct {
		contact, ticket, key, value string
	}{
		"a contact": {contactID, "", "where[contactId]", contactID},
		"a ticket":  {"", ticketID, "where[ticketId]", ticketID},
	} {
		t.Run(name, func(t *testing.T) {
			_, queries, err := listEvents(t, map[string]string{"1": `{"data":[],"lastPage":1}`}, scoped(window, tc.contact, tc.ticket))
			if err != nil {
				t.Fatalf("ListEvents: %v", err)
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

func TestListEventsWithARecordWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	_, _, err := listEvents(t, map[string]string{"1": `{"data":[{"timestamp":"2026-11-20T13:00:00Z","type":"summary"}]}`}, scoped(window, contactID, ""))
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

func TestListEventsOfTheLastPageHasNoNextToken(t *testing.T) {
	page, _, err := listEvents(t, map[string]string{"1": `{"data":[],"lastPage":1}`}, scoped(window, contactID, ""))
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if page.Next != "" || page.Items == nil {
		t.Errorf("page = %s, want no next token and items []", testutil.Dump(page))
	}
}

// An Event is told by its type alone, as events list filters it, so a
// ticket record marked isComment is still an Event.
func TestGetEventOfACommentMarkedTicketRecordIsAnEvent(t *testing.T) {
	got, err := getEvent(t,
		`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","isComment":true,"data":{"ticketClose":true}}`)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if got.Type != activity.EventTypeTicketClose {
		t.Errorf("type = %q, want ticket_close", got.Type)
	}
}

// An Event is told by its type alone: an absent or null isComment changes
// nothing.
func TestGetEventIgnoresAnAbsentOrNullIsComment(t *testing.T) {
	for name, body := range map[string]string{
		"isComment absent": `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary"}`,
		"isComment null":   `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","isComment":null}`,
	} {
		e, err := getEvent(t, body)
		if err != nil || e.Type != activity.EventTypeSummary {
			t.Errorf("%s: GetEvent = %+v, %v; want the summary Event", name, e, err)
		}
	}
}
