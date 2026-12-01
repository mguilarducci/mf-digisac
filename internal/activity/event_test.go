package activity_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const eventPath = "/api/v1/messages/e1"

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
	return svc.GetEvent(context.Background(), "e1")
}

func TestGetEventReturnsTheEventModel(t *testing.T) {
	got, err := getEvent(t, fullTransfer)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	want := activity.Event{
		Base: activity.Base{
			ID:               "e1",
			Timestamp:        *at("2026-11-20T13:00:00Z"),
			Contact:          &activity.Ref{ID: "c1", Name: ptr("Maria")},
			Ticket:           &activity.TicketRef{ID: "t1", Protocol: ptr("2026112000001")},
			Author:           activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1"), Name: ptr("Ada Lovelace")},
			Text:             ptr("Billing question"),
			CreatedAt:        at("2026-11-20T13:00:01Z"),
			UpdatedAt:        at("2026-11-20T13:00:02Z"),
			Service:          &activity.Ref{ID: "s1"},
			TicketUser:       &activity.Ref{ID: "u2"},
			TicketDepartment: &activity.Ref{ID: "d2"},
		},
		Type: activity.EventTypeTicketTransfer,
		Assignment: &activity.Assignment{
			From: activity.Party{User: &activity.Ref{ID: "u1"}, Department: &activity.Ref{ID: "d1"}},
			To:   activity.Party{User: &activity.Ref{ID: "u2"}, Department: &activity.Ref{ID: "d2"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("event =\n%s\nwant\n%s", dump(got), dump(want))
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
			activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1"), Name: ptr("Ada")},
		},
		"a User acted, not the record's User": {
			ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":{"byUserId":"u9"}}`),
			activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u9")},
		},
		"the automatic distribution": {
			ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":{"byUserId":"u1","fromDistribution":true}}`),
			activity.Author{Kind: activity.AuthorKindDigisac},
		},
		"no User acted": {
			ticketRecord(`{"ticketOpen":true,"ticketTransferSnapshot":{"byUserId":null}}`),
			activity.Author{Kind: activity.AuthorKindDigisac},
		},
		"no snapshot": {
			ticketRecord(`{"ticketClose":true}`),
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
				t.Errorf("author = %s, want %s", dump(got.Author), dump(tc.want))
			}
		})
	}
}

// text is the transfer comment of a ticket record and the text of a
// summary.
func TestGetEventsTextIsTheTransferCommentOrTheSummary(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want *string
	}{
		"a transfer comment": {
			ticketRecord(`{"ticketTransfer":true,"ticketTransferSnapshot":{"byUserId":"u1","comments":"Billing question"}}`),
			ptr("Billing question"),
		},
		"a ticket record without a comment": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","text":"ignored",` +
				`"data":{"ticketClose":true,"ticketTransferSnapshot":{"comments":null}}}`,
			nil,
		},
		"a summary": {
			`{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary","text":"The customer asked for a refund"}`,
			ptr("The customer asked for a refund"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getEvent(t, tc.body)
			if err != nil {
				t.Fatalf("GetEvent: %v", err)
			}
			if !reflect.DeepEqual(got.Text, tc.want) {
				t.Errorf("text = %s, want %s", dump(got.Text), dump(tc.want))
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
			&activity.Assignment{To: activity.Party{Department: &activity.Ref{ID: "d1"}}},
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
				t.Errorf("assignment = %s, want %s", dump(got.Assignment), dump(tc.want))
			}
		})
	}
}

func TestGetEventOfAnotherKindOfRecordIsNotFound(t *testing.T) {
	for name, body := range map[string]string{
		"a message":       `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"text":"hi"}`,
		"a comment":       `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":true}`,
		"a comment type":  `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"comment"}`,
		"a marked ticket": `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","isComment":true}`,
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
			ID: "e1", Timestamp: *at("2026-11-20T13:00:00Z"),
			Author: activity.Author{Kind: activity.AuthorKindDigisac},
		},
		Type:       activity.EventTypeTicketTransfer,
		Assignment: &activity.Assignment{From: activity.Party{User: &activity.Ref{ID: "u1"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("event =\n%s\nwant\n%s", dump(got), dump(want))
	}
}
