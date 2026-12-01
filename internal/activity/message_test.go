package activity_test

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const messagePath = "/api/v1/messages/m1"

// fullMessage is a wire message record with every key the CLI reads set,
// plus keys it leaves out on purpose, such as the File's signed url.
const fullMessage = `{
  "id": "m1",
  "timestamp": "2026-11-20T10:00:00.000-03:00",
  "type": "image",
  "isComment": false,
  "isFromMe": false,
  "isFromBot": false,
  "text": "the photo",
  "contactId": "g1",
  "ticketId": "t1",
  "userId": null,
  "fromId": "c9",
  "serviceId": "s1",
  "ticketUserId": "u2",
  "ticketDepartmentId": "d1",
  "accountId": "acc_should_not_print",
  "quotedMessageId": "m0",
  "reactionParentMessageId": null,
  "obfuscated": false,
  "origin": null,
  "sent": true,
  "createdAt": "2026-11-20T13:00:01.000Z",
  "updatedAt": "2026-11-20T13:00:02.000Z",
  "deletedAt": null,
  "data": {
    "ack": 2,
    "edited": true,
    "softRevoked": false,
    "hasReaction": true,
    "isNew": true,
    "location": {"lat": -23.5, "lng": -46.6, "previewUrl": "https://example.com/should_not_print"},
    "vcard": [{"vcard": "BEGIN:VCARD\nFN:Ana\nEND:VCARD"}]
  },
  "mentionedList": [{"id": "c7", "idFromService": "should_not_print", "name": "Bruno", "numberToRender": "x"}],
  "file": {
    "id": "f1", "url": "https://storage.example.com/signed_should_not_print", "name": "photo.jpg",
    "publicFilename": "f1.jpg", "checksum": "abc123", "mimetype": "image/jpeg", "extension": "jpg",
    "accountId": "acc_should_not_print"
  },
  "contact": {"id": "g1", "name": "Family group"},
  "from": {"id": "c9", "name": "Maria"},
  "ticket": {"id": "t1", "protocol": "2026112000001"}
}`

func getMessage(t *testing.T, body string) (activity.Message, error) {
	t.Helper()
	svc, _ := newService(t, testutil.Routes{messagePath: {"": body}})
	return svc.GetMessage(context.Background(), "m1")
}

// msg is a minimal wire message record, from the Contact, with extra keys
// spliced in; a key in extra overrides the same key before it.
func msg(extra string) string {
	if extra != "" {
		extra = "," + extra
	}
	return `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false,"isFromMe":false,"isFromBot":false` + extra + `}`
}

// In a group, contact is the group and author the member who wrote.
func TestGetMessageReturnsTheMessageModel(t *testing.T) {
	got, err := getMessage(t, fullMessage)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	image, device, quoted := activity.MessageTypeImage, activity.AckDevice, "m0"
	want := activity.Message{
		Base: activity.Base{
			ID:               "m1",
			Timestamp:        *at("2026-11-20T13:00:00Z"),
			Contact:          &activity.Ref{ID: "g1", Name: ptr("Family group")},
			Ticket:           &activity.TicketRef{ID: "t1", Protocol: ptr("2026112000001")},
			Author:           activity.Author{Kind: activity.AuthorKindContact, ID: ptr("c9"), Name: ptr("Maria")},
			Text:             ptr("the photo"),
			CreatedAt:        at("2026-11-20T13:00:01Z"),
			UpdatedAt:        at("2026-11-20T13:00:02Z"),
			Service:          &activity.Ref{ID: "s1"},
			TicketUser:       &activity.Ref{ID: "u2"},
			TicketDepartment: &activity.Ref{ID: "d1"},
		},
		Type: &image,
		File: &activity.File{
			ID: "f1", Name: ptr("photo.jpg"), Mimetype: ptr("image/jpeg"), Extension: ptr("jpg"), Checksum: ptr("abc123"),
		},
		QuotedMessage: &activity.IDRef{ID: quoted},
		Ack:           &device,
		Edited:        ptr(true),
		Revoked:       ptr(false),
		HasReaction:   ptr(true),
		Location:      &activity.Location{Lat: -23.5, Lng: -46.6},
		VCards:        []string{"BEGIN:VCARD\nFN:Ana\nEND:VCARD"},
		Mentions:      []activity.Ref{{ID: "c7", Name: ptr("Bruno")}},
		Obfuscated:    ptr(false),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("message =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetMessageOfAMinimalMessageMakesEveryOptionalPartNullTheFlagsFalseAndListsEmpty(t *testing.T) {
	got, err := getMessage(t, msg(""))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	chat := activity.MessageTypeChat
	want := activity.Message{
		Base:        activity.Base{ID: "m1", Timestamp: *at("2026-11-20T13:00:00Z"), Author: activity.Author{Kind: activity.AuthorKindContact}},
		Type:        &chat,
		Edited:      ptr(false),
		Revoked:     ptr(false),
		HasReaction: ptr(false),
		VCards:      []string{},
		Mentions:    []activity.Ref{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("message =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetMessageAsksForTheSpecsIncludesPlusReactions(t *testing.T) {
	svc, srv := newService(t, testutil.Routes{messagePath: {"": fullMessage}})
	if _, err := svc.GetMessage(context.Background(), "m1"); err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	want := []url.Values{{
		"include[0]": {"file"}, "include[1]": {"contact"}, "include[2]": {"ticket"},
		"include[3]": {"from"}, "include[4]": {"user"}, "include[5]": {"reactions"},
	}}
	if got := srv.RequestedQueries(messagePath); !reflect.DeepEqual(got, want) {
		t.Errorf("queries = %v, want %v", got, want)
	}
}

func TestGetMessageOfACommentOrAnEventIsNotFound(t *testing.T) {
	for name, body := range map[string]string{
		"a comment by its mark":  `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":true}`,
		"a comment by its type":  `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"comment"}`,
		"a ticket event":         `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"ticket"}`,
		"a summary event":        `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"summary"}`,
		"a bot action event":     `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"bot_action"}`,
		"an empty 200":           ``,
		"a JSON null":            `null`,
		"a missing record (404)": `-`,
	} {
		t.Run(name, func(t *testing.T) {
			routes := testutil.Routes{messagePath: {"": body}}
			if body == "-" {
				routes = testutil.Routes{}
			}
			svc, _ := newService(t, routes)
			_, err := svc.GetMessage(context.Background(), "m1")
			if !errors.Is(err, digisac.ErrNotFound) {
				t.Errorf("err = %v, want it to wrap ErrNotFound", err)
			}
		})
	}
}

func TestGetMessageWithoutAUsableIDOrTimestampIsAnUnexpectedResponse(t *testing.T) {
	for name, body := range map[string]string{
		"no id":                `{"timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false}`,
		"no timestamp":         `{"id":"m1","type":"chat","isComment":false}`,
		"unparsable timestamp": `{"id":"m1","timestamp":"yesterday","type":"chat","isComment":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := getMessage(t, body)
			if !errors.Is(err, digisac.ErrUnexpectedResponse) {
				t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
			}
		})
	}
}

// author.kind comes from isFromBot, then isFromMe; otherwise the Contact
// (or, in a group, the member) wrote it.
func TestGetMessagesAuthor(t *testing.T) {
	for name, tc := range map[string]struct {
		extra string
		want  activity.Author
	}{
		"the contact": {
			`"isFromMe":false,"fromId":"c1","from":{"id":"c1","name":"Maria"}`,
			activity.Author{Kind: activity.AuthorKindContact, ID: ptr("c1"), Name: ptr("Maria")},
		},
		"the contact, from not included": {
			`"isFromMe":false,"fromId":"c1"`,
			activity.Author{Kind: activity.AuthorKindContact, ID: ptr("c1")},
		},
		"a user": {
			`"isFromMe":true,"isFromBot":false,"userId":"u1","fromId":"c0","user":{"id":"u1","name":"Ada"}`,
			activity.Author{Kind: activity.AuthorKindUser, ID: ptr("u1"), Name: ptr("Ada")},
		},
		"a user from the phone": {
			`"isFromMe":true,"isFromBot":false,"userId":null`,
			activity.Author{Kind: activity.AuthorKindUser},
		},
		"a bot": {
			`"isFromMe":true,"isFromBot":true,"userId":"u1","fromId":"c0"`,
			activity.Author{Kind: activity.AuthorKindBot},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getMessage(t, msg(tc.extra))
			if err != nil {
				t.Fatalf("GetMessage: %v", err)
			}
			if !reflect.DeepEqual(got.Author, tc.want) {
				t.Errorf("author = %s, want %s", dump(got.Author), dump(tc.want))
			}
		})
	}
}

func TestGetMessageConvertsEveryType(t *testing.T) {
	for _, raw := range []string{"chat", "audio", "ptt", "video", "image", "document", "vcard", "location", "email", "sticker", "reaction", "hsm"} {
		got, err := getMessage(t, msg(`"type":"`+raw+`"`))
		if err != nil {
			t.Fatalf("GetMessage %s: %v", raw, err)
		}
		if got.Type == nil || string(*got.Type) != raw || !got.Type.IsValid() {
			t.Errorf("type %s = %v, want the valid MessageType %s", raw, got.Type, raw)
		}
	}
}

func TestGetMessagePrintsAnUnknownTypeAsUnknownAndTheRestAsUsual(t *testing.T) {
	got, err := getMessage(t, msg(`"type":"call_log","text":"missed call"`))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.Type == nil || *got.Type != "unknown{call_log}" {
		t.Errorf("type = %v, want unknown{call_log}", got.Type)
	}
	if got.Text == nil || *got.Text != "missed call" {
		t.Errorf("text = %v, want missed call", got.Text)
	}
}

// ack is WhatsApp's numeric delivery scale, sent as a number or a string.
func TestGetMessageConvertsTheAck(t *testing.T) {
	for raw, want := range map[string]activity.Ack{
		`-1`: activity.AckError, `"error"`: activity.AckError, `0`: activity.AckPending, `1`: activity.AckServer,
		`2`: activity.AckDevice, `"3"`: activity.AckRead, `4`: activity.AckPlayed, `7`: "unknown{7}",
	} {
		got, err := getMessage(t, msg(`"data":{"ack":`+raw+`}`))
		if err != nil {
			t.Fatalf("GetMessage ack %s: %v", raw, err)
		}
		if got.Ack == nil || *got.Ack != want {
			t.Errorf("ack %s = %v, want %s", raw, got.Ack, want)
		}
	}
}

func TestGetMessageConvertsTheOrigin(t *testing.T) {
	for raw, want := range map[string]activity.Origin{
		`"user"`: activity.OriginUser, `"bot"`: activity.OriginBot, `"ticket"`: "unknown{ticket}",
	} {
		got, err := getMessage(t, msg(`"origin":`+raw))
		if err != nil {
			t.Fatalf("GetMessage origin %s: %v", raw, err)
		}
		if got.Origin == nil || *got.Origin != want {
			t.Errorf("origin %s = %v, want %s", raw, got.Origin, want)
		}
	}
}

// A null type makes no Message (isMessage); a null ack or origin prints as
// null.
func TestGetMessagePrintsNullEnumsAsNull(t *testing.T) {
	got, err := getMessage(t, msg(`"origin":null,"data":{"ack":null}`))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.Ack != nil || got.Origin != nil {
		t.Errorf("ack, origin = %v, %v; want both null", got.Ack, got.Origin)
	}
}

// A reaction is a Message of type reaction with its parent message.
func TestGetMessageOfAReactionHasItsParentMessage(t *testing.T) {
	got, err := getMessage(t, msg(`"type":"reaction","text":"👍","reactionParentMessageId":"m0"`))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.ReactionParentMessage == nil || got.ReactionParentMessage.ID != "m0" {
		t.Errorf("reaction_parent_message = %v, want {m0}", got.ReactionParentMessage)
	}
}

func TestGetMessageReadsEachVCardShape(t *testing.T) {
	for name, tc := range map[string]struct {
		raw  string
		want []string
	}{
		"one string":          {`"BEGIN:VCARD"`, []string{"BEGIN:VCARD"}},
		"objects":             {`[{"vcard":"A"},{"vcard":"B"}]`, []string{"A", "B"}},
		"strings":             {`["A","B"]`, []string{"A", "B"}},
		"something else":      {`7`, []string{}},
		"an odd item skipped": {`[{"vcard":"A"},{"x":1}]`, []string{"A"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getMessage(t, msg(`"data":{"vcard":`+tc.raw+`}`))
			if err != nil {
				t.Fatalf("GetMessage: %v", err)
			}
			if !reflect.DeepEqual(got.VCards, tc.want) {
				t.Errorf("vcards = %q, want %q", got.VCards, tc.want)
			}
		})
	}
}

func TestGetMessagePrintsMalformedOptionalValuesAsNullAndTheRestAsUsual(t *testing.T) {
	got, err := getMessage(t, msg(`"text":"hi","file":{"name":"x.pdf"},"data":{"ack":{"x":1},"edited":"yes",`+
		`"location":{"lat":"north","lng":1}},"quotedMessageId":7,"mentionedList":[{"name":"no id"},{"id":"c7"}],"deletedAt":"never"`))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.File != nil || got.Ack != nil || got.Edited != nil || got.Location != nil || got.QuotedMessage != nil || got.DeletedAt != nil {
		t.Errorf("file, ack, edited, location, quoted_message, deleted_at = %s; want all null", dump([]any{got.File, got.Ack, got.Edited, got.Location, got.QuotedMessage, got.DeletedAt}))
	}
	if want := []activity.Ref{{ID: "c7"}}; !reflect.DeepEqual(got.Mentions, want) {
		t.Errorf("mentions = %s, want %s", dump(got.Mentions), dump(want))
	}
	if got.Text == nil || *got.Text != "hi" {
		t.Errorf("text = %v, want hi", got.Text)
	}
}

// The API sends edited, softRevoked and hasReaction only when true: an
// absent key or a null is false, and only a value of the wrong type is null.
func TestGetMessageReadsAnAbsentFlagAsFalseAndAMalformedOneAsNull(t *testing.T) {
	for name, tc := range map[string]struct {
		data string
		want *bool
	}{
		"no data":     {``, ptr(false)},
		"key absent":  {`"data":{}`, ptr(false)},
		"null":        {`"data":{"edited":null,"softRevoked":null,"hasReaction":null}`, ptr(false)},
		"true":        {`"data":{"edited":true,"softRevoked":true,"hasReaction":true}`, ptr(true)},
		"false":       {`"data":{"edited":false,"softRevoked":false,"hasReaction":false}`, ptr(false)},
		"wrong types": {`"data":{"edited":"yes","softRevoked":1,"hasReaction":{}}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := getMessage(t, msg(tc.data))
			if err != nil {
				t.Fatalf("GetMessage: %v", err)
			}
			for flag, v := range map[string]*bool{"edited": got.Edited, "revoked": got.Revoked, "has_reaction": got.HasReaction} {
				if !reflect.DeepEqual(v, tc.want) {
					t.Errorf("%s = %s, want %s", flag, dump(v), dump(tc.want))
				}
			}
		})
	}
}

// A reaction without a usable id still prints, its id null: no row is
// hidden. A null entry of the list is no reaction.
func TestGetMessagePrintsAReactionWithoutAnIDWithANullID(t *testing.T) {
	const fromContact = `"isFromMe":false,"isFromBot":false,`
	got, err := getMessage(t, msg(`"reactions":[null,{`+fromContact+`"id":"r1","timestamp":"2026-11-20T13:05:00Z","text":"👍"},`+
		`{`+fromContact+`"timestamp":"2026-11-20T13:06:00Z","text":"❤️"},{`+fromContact+`"id":7,"text":"😮"}]`))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	contact := activity.Author{Kind: activity.AuthorKindContact}
	want := []activity.Reaction{
		{ID: ptr("r1"), Timestamp: at("2026-11-20T13:05:00Z"), Author: contact, Text: ptr("👍")},
		{Timestamp: at("2026-11-20T13:06:00Z"), Author: contact, Text: ptr("❤️")},
		{Author: contact, Text: ptr("😮")},
	}
	if !reflect.DeepEqual(got.Reactions, want) {
		t.Errorf("reactions =\n%s\nwant\n%s", dump(got.Reactions), dump(want))
	}
}

// The API leaves a false flag out, so an absent isComment is false: the
// record is a Message. Only an explicit null keeps SQL's NULL, which no list
// keeps.
func TestGetMessageReadsAnAbsentIsCommentAsFalse(t *testing.T) {
	if _, err := getMessage(t, `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat"}`); err != nil {
		t.Errorf("isComment absent: GetMessage = %v, want the Message", err)
	}
	_, err := getMessage(t, `{"id":"m1","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":null}`)
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Errorf("isComment null: err = %v, want ErrNotFound", err)
	}
}
