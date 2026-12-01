package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const commentPath = "/api/v1/messages/k1"

// fullComment is a wire comment record with every key the CLI reads set,
// plus keys it leaves out on purpose.
const fullComment = `{
  "id": "k1",
  "timestamp": "2026-11-20T10:00:00.000-03:00",
  "type": "comment",
  "isComment": true,
  "isFromMe": true,
  "isFromBot": false,
  "text": "Called the customer back",
  "contactId": "c1",
  "ticketId": "t1",
  "userId": "u1",
  "fromId": null,
  "serviceId": "s1",
  "ticketUserId": "u2",
  "ticketDepartmentId": "d1",
  "accountId": "acc_should_not_print",
  "createdAt": "2026-11-20T13:00:01.000Z",
  "updatedAt": "2026-11-20T13:00:02.000Z",
  "contact": {"id": "c1", "name": "Maria", "accountId": "acc_should_not_print"},
  "ticket": {"id": "t1", "protocol": "2026112000001", "isOpen": true},
  "user": {"id": "u1", "name": "Ada Lovelace", "email": "ada@example.com"}
}`

// newService returns an activity service backed by a real client for a fake
// API serving routes. It isolates the config dir and credentials; tests that
// call it must not use t.Parallel.
func newService(t *testing.T, routes testutil.Routes) (activity.Service, *testutil.FakeServer) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIGISAC_URL", "")
	t.Setenv("DIGISAC_TOKEN", "")
	srv := testutil.NewFakeDigisac(t, routes)
	return activity.NewService(digisac.New(srv.URL, testutil.FakeToken, nil)), srv
}

func getComment(t *testing.T, body string) (activity.Comment, error) {
	t.Helper()
	svc, _ := newService(t, testutil.Routes{commentPath: {"": body}})
	return svc.GetComment(context.Background(), "k1")
}

func ptr[T any](v T) *T { return &v }

func at(s string) *time.Time {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return &v
}

func dump(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err.Error()
	}
	return string(b)
}

func TestGetCommentReturnsTheCommentModel(t *testing.T) {
	got, err := getComment(t, fullComment)
	if err != nil {
		t.Fatalf("GetComment: %v", err)
	}
	want := activity.Comment{Base: activity.Base{
		ID:               "k1",
		Timestamp:        *at("2026-11-20T13:00:00Z"),
		Contact:          &activity.Ref{ID: "c1", Name: ptr("Maria")},
		Ticket:           &activity.TicketRef{ID: "t1", Protocol: ptr("2026112000001")},
		Author:           activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1"), Name: ptr("Ada Lovelace")},
		Text:             ptr("Called the customer back"),
		CreatedAt:        at("2026-11-20T13:00:01Z"),
		UpdatedAt:        at("2026-11-20T13:00:02Z"),
		Service:          &activity.Ref{ID: "s1"},
		TicketUser:       &activity.Ref{ID: "u2"},
		TicketDepartment: &activity.Ref{ID: "d1"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("comment =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetCommentAsksForTheSpecsIncludes(t *testing.T) {
	svc, srv := newService(t, testutil.Routes{commentPath: {"": fullComment}})
	if _, err := svc.GetComment(context.Background(), "k1"); err != nil {
		t.Fatalf("GetComment: %v", err)
	}
	want := []url.Values{{
		"include[0]": {"file"}, "include[1]": {"contact"}, "include[2]": {"ticket"},
		"include[3]": {"from"}, "include[4]": {"user"},
	}}
	if got := srv.RequestedQueries(commentPath); !reflect.DeepEqual(got, want) {
		t.Errorf("queries = %v, want %v", got, want)
	}
}

// A record is a Comment when isComment is true or its type is comment.
func TestGetCommentTellsACommentByEitherMark(t *testing.T) {
	for name, body := range map[string]string{
		"isComment": `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":true}`,
		"type":      `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"comment"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := getComment(t, body); err != nil {
				t.Errorf("GetComment: %v", err)
			}
		})
	}
}

func TestGetCommentOfAnotherKindOfRecordIsNotFound(t *testing.T) {
	for name, body := range map[string]string{
		"a message": `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"text":"hi"}`,
		"an event":  `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","isComment":false}`,
		// An Event type wins over the isComment mark: the record is an Event.
		"a marked ticket":     `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"ticket","isComment":true}`,
		"a marked summary":    `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"summary","isComment":true}`,
		"a marked bot_action": `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"bot_action","isComment":true}`,
		"no type nor mark":    `{"id":"k1","timestamp":"2026-11-20T13:00:00Z"}`,
		"an empty 200":        ``,
		"a JSON null":         `null`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := getComment(t, body)
			if !errors.Is(err, digisac.ErrNotFound) {
				t.Errorf("err = %v, want it to wrap ErrNotFound", err)
			}
		})
	}
}

// author is never null, and a Comment's author is always a User, even when
// the record carries no user.
func TestGetCommentsAuthorIsAlwaysAUser(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want activity.Author
	}{
		"with its user": {
			`{"id":"k1","timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment","userId":"u1","user":{"id":"u1","name":"Ada"}}`,
			activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1"), Name: ptr("Ada")},
		},
		"its user not included": {
			`{"id":"k1","timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment","userId":"u1"}`,
			activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1")},
		},
		"from a bot, still a user": {
			`{"id":"k1","timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment","isFromBot":true,"isFromMe":false,"userId":"u1"}`,
			activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1")},
		},
		"no user at all": {
			`{"id":"k1","timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment"}`,
			activity.Author{Kind: activity.AuthorKindUser},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getComment(t, tc.body)
			if err != nil {
				t.Fatalf("GetComment: %v", err)
			}
			if !reflect.DeepEqual(got.Author, tc.want) {
				t.Errorf("author = %s, want %s", dump(got.Author), dump(tc.want))
			}
		})
	}
}

func TestGetCommentOfAnEmptyCommentMakesEveryOptionalPartNull(t *testing.T) {
	got, err := getComment(t, `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment"}`)
	if err != nil {
		t.Fatalf("GetComment: %v", err)
	}
	want := activity.Comment{Base: activity.Base{
		ID: "k1", Timestamp: *at("2026-11-20T13:00:00Z"), Author: activity.Author{Kind: activity.AuthorKindUser},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("comment =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetCommentPrintsAMalformedOptionalValueAsNullAndTheRestAsUsual(t *testing.T) {
	got, err := getComment(t, `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment",`+
		`"text":{"odd":1},"contactId":7,"createdAt":"yesterday","ticketId":"t1","ticket":"odd","userId":"u1"}`)
	if err != nil {
		t.Fatalf("GetComment: %v", err)
	}
	want := activity.Comment{Base: activity.Base{
		ID: "k1", Timestamp: *at("2026-11-20T13:00:00Z"),
		Ticket: &activity.TicketRef{ID: "t1"},
		Author: activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1")},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("comment =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

// Only the id and the timestamp, the Time window's column, are required.
func TestGetCommentWithoutAUsableIDOrTimestampIsAnUnexpectedResponse(t *testing.T) {
	for name, body := range map[string]string{
		"no id":                `{"timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment"}`,
		"an id of wrong type":  `{"id":7,"timestamp":"2026-11-20T13:00:00Z","isComment":true,"type":"comment"}`,
		"no timestamp":         `{"id":"k1","isComment":true,"type":"comment"}`,
		"unparsable timestamp": `{"id":"k1","timestamp":"yesterday","isComment":true,"type":"comment"}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := getComment(t, body)
			if !errors.Is(err, digisac.ErrUnexpectedResponse) {
				t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
			}
		})
	}
}

func TestGetCommentPassesTheClientSentinelsThrough(t *testing.T) {
	svc, _ := newService(t, testutil.Routes{})
	_, err := svc.GetComment(context.Background(), "k1")
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Errorf("err = %v, want it to wrap ErrNotFound", err)
	}
}

// deleted_at is kept on every Activity (ADR 0002, #93): a Comment and an
// Event keep the record's deletedAt as a Message does.
func TestEveryActivityKeepsDeletedAt(t *testing.T) {
	const deleted = `"deletedAt":"2026-11-21T09:00:00.000-03:00"`
	svc, _ := newService(t, testutil.Routes{
		"/api/v1/messages/c1": {"": `{"id":"c1","timestamp":"2026-11-20T13:00:00Z","type":"comment","isComment":true,` + deleted + `}`},
		"/api/v1/messages/e1": {"": `{"id":"e1","timestamp":"2026-11-20T13:00:00Z","type":"summary",` + deleted + `}`},
		"/api/v1/messages/m1": {"": `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,` + deleted + `}`},
	})
	ctx := context.Background()
	c, err := svc.GetComment(ctx, "c1")
	if err != nil {
		t.Fatal(err)
	}
	e, err := svc.GetEvent(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	m, err := svc.GetMessage(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	want := at("2026-11-21T12:00:00Z")
	for kind, got := range map[string]*time.Time{"comment": c.DeletedAt, "event": e.DeletedAt, "message": m.DeletedAt} {
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s deleted_at = %s, want %s", kind, dump(got), dump(want))
		}
	}
}

// The API leaves a false flag out, so an absent isComment is false: a
// record of type chat without it is no Comment, one of type comment still
// is. An explicit null is SQL's NULL, which the type comment still keeps.
func TestGetCommentReadsAnAbsentIsCommentAsFalse(t *testing.T) {
	_, err := getComment(t, `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"chat"}`)
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Errorf("type chat, isComment absent: err = %v, want ErrNotFound", err)
	}
	for name, body := range map[string]string{
		"isComment absent": `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"comment"}`,
		"isComment null":   `{"id":"k1","timestamp":"2026-11-20T13:00:00Z","type":"comment","isComment":null}`,
	} {
		if _, err := getComment(t, body); err != nil {
			t.Errorf("type comment, %s: GetComment = %v, want the Comment", name, err)
		}
	}
}
