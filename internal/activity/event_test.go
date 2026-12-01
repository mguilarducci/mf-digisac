package activity_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/activity"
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
