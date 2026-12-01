package contact_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const contactPath = "/api/v1/contacts/c1"

// fullContact is a wire Contact with every key the CLI reads set, plus keys
// it leaves out on purpose.
const fullContact = `{
  "id": "c1",
  "idFromService": "5511900000000@c.us",
  "name": "Maria",
  "internalName": "Maria (billing)",
  "alternativeName": "Mary",
  "isGroup": false, "isBroadcast": false, "isMe": false,
  "isMyContact": true, "hadChat": true, "visible": true,
  "status": "online", "isSilenced": true,
  "data": {
    "number": "5511900000000", "email": "maria@example.com",
    "botIsRunning": true, "lidId": "123@lid", "jidId": "5511900000000@s.whatsapp.net",
    "validNumber": "5511900000000", "valid": true,
    "info": {"birthday": "1990-01-02", "cpf": "000.000.000-00", "rg": "00.000.000-0",
      "gender": "f", "email": "maria@work.example.com", "phoneNumbers": "+55 11 90000-0000",
      "city": "Sao Paulo", "state": "SP", "company": "Example Ltd"},
    "groupSyncedAt": "2026-01-05T10:00:00.000Z",
    "groupSettings": {"description": "Group about things", "inviteUrl": "https://chat.example.com/x",
      "onlyAdminCanSend": true, "onlyAdminCanEditProperties": false,
      "onlyAdminCanAddMembers": true, "onlyAdminCanApproveMembers": false},
    "webchat": {"followUpToken": "secret_should_not_print"}
  },
  "note": "VIP",
  "unread": 3,
  "lastMessageAt": "2026-02-01T12:00:00.000Z",
  "unsubscribed": false,
  "lastContactMessageAt": "2026-02-01T11:59:00.000-03:00",
  "acceptedTermAt": "2026-01-01T00:00:00.000Z",
  "hsmExpirationTime": "2026-02-02T12:00:00.000Z",
  "block": true,
  "dataBlock": {"level": 3, "byUserId": "u9", "date": "2026-01-20T08:00:00.000Z", "description": "spam"},
  "origin": "campaign",
  "archivedAt": "2026-01-25T00:00:00.000Z",
  "accountId": "acc_should_not_print",
  "serviceId": "s1",
  "defaultDepartmentId": "d1",
  "defaultUserId": "u1",
  "currentTicketId": "t1",
  "lastMessageId": "m1",
  "personId": "p1",
  "contactBlockListControlId": "ctl_should_not_print",
  "createdAt": "2025-12-01T00:00:00.000Z",
  "updatedAt": "2026-02-01T12:00:00.000Z",
  "deletedAt": null,
  "service": {"id": "s1", "name": "Support WhatsApp", "accountId": "acc_should_not_print"},
  "currentTicket": {"id": "t1", "protocol": "2026020100001", "isOpen": true},
  "tags": [{"id": "g1", "label": "VIP", "backgroundColor": "#fff"}],
  "customFields": {
    "Plan": {"name": "Plan", "value": "gold", "id": "v1", "type": "list", "fieldId": "f1"},
    "Contract": {"name": "Contract", "value": {"start": "2026-01-01", "end": "2026-12-31"}, "id": "v2", "type": "date-range", "fieldId": "f2"}
  }
}`

// newService returns a contact service backed by a real client for a fake API
// serving routes. It isolates the config dir and credentials; tests that call
// it must not use t.Parallel.
func newService(t *testing.T, routes testutil.Routes) (contact.Service, *testutil.FakeServer) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIGISAC_URL", "")
	t.Setenv("DIGISAC_TOKEN", "")
	srv := testutil.NewFakeDigisac(t, routes)
	return contact.NewService(digisac.New(srv.URL, testutil.FakeToken, nil)), srv
}

func getContact(t *testing.T, body string) (contact.Contact, error) {
	t.Helper()
	svc, _ := newService(t, testutil.Routes{contactPath: {"": body}})
	return svc.Get(context.Background(), "c1")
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

func TestGetReturnsTheContactModel(t *testing.T) {
	got, err := getContact(t, fullContact)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	level := contact.BlockLevelManuallyBlocked
	origin := contact.OriginCampaign
	want := contact.Contact{
		ID:                   "c1",
		Name:                 ptr("Maria"),
		InternalName:         ptr("Maria (billing)"),
		AlternativeName:      ptr("Mary"),
		Type:                 ptr(contact.TypeIndividual),
		Phone:                ptr("5511900000000"),
		Email:                ptr("maria@example.com"),
		Handle:               ptr("5511900000000@c.us"),
		Service:              &contact.Ref{ID: "s1", Name: ptr("Support WhatsApp")},
		CurrentTicket:        &contact.TicketRef{ID: "t1", Protocol: ptr("2026020100001")},
		LastMessageAt:        at("2026-02-01T12:00:00Z"),
		LastContactMessageAt: at("2026-02-01T14:59:00Z"),
		Unread:               ptr(3),
		Archived:             true,
		Visible:              ptr(true),
		ArchivedAt:           at("2026-01-25T00:00:00Z"),
		CreatedAt:            at("2025-12-01T00:00:00Z"),
		UpdatedAt:            at("2026-02-01T12:00:00Z"),
		LastMessage:          &contact.MessageRef{ID: "m1"},
		Status:               ptr(contact.StatusOnline),
		Origin:               &origin,
		Saved:                ptr(true),
		HadChat:              ptr(true),
		Silenced:             ptr(true),
		Unsubscribed:         ptr(false),
		BotRunning:           ptr(true),
		Note:                 ptr("VIP"),
		AcceptedTermAt:       at("2026-01-01T00:00:00Z"),
		HSMExpiresAt:         at("2026-02-02T12:00:00Z"),
		DefaultUser:          &contact.Ref{ID: "u1"},
		DefaultDepartment:    &contact.Ref{ID: "d1"},
		Person:               &contact.Ref{ID: "p1"},
		Block: &contact.Block{
			Blocked: true, Level: &level, ByUser: &contact.Ref{ID: "u9"},
			At: at("2026-01-20T08:00:00Z"), Description: ptr("spam"),
		},
		Info: &contact.Info{
			Birthday: ptr("1990-01-02"), CPF: ptr("000.000.000-00"), RG: ptr("00.000.000-0"),
			Gender: ptr("f"), Email: ptr("maria@work.example.com"), Phones: ptr("+55 11 90000-0000"),
			City: ptr("Sao Paulo"), State: ptr("SP"), Company: ptr("Example Ltd"),
		},
		WhatsApp: &contact.WhatsApp{
			LID: ptr("123@lid"), JID: ptr("5511900000000@s.whatsapp.net"),
			ValidPhone: ptr("5511900000000"), Valid: ptr(true),
		},
		Group: &contact.Group{
			Description: ptr("Group about things"), InviteURL: ptr("https://chat.example.com/x"),
			OnlyAdminCanSend: ptr(true), OnlyAdminCanEdit: ptr(false),
			OnlyAdminCanAddMembers: ptr(true), OnlyAdminCanApproveMembers: ptr(false),
			SyncedAt: at("2026-01-05T10:00:00Z"),
		},
		Tags: []contact.Tag{{ID: "g1", Name: ptr("VIP")}},
		CustomFields: []contact.CustomField{
			{Name: "Contract", Type: ptr(contact.CustomFieldTypeDateRange), Value: json.RawMessage(`{"start": "2026-01-01", "end": "2026-12-31"}`)},
			{Name: "Plan", Type: ptr(contact.CustomFieldTypeList), Value: json.RawMessage(`"gold"`)},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetAsksForTheServiceTicketTagsAndCustomFields(t *testing.T) {
	svc, srv := newService(t, testutil.Routes{contactPath: {"": fullContact}})
	if _, err := svc.Get(context.Background(), "c1"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	queries := srv.RequestedQueries(contactPath)
	if len(queries) != 1 {
		t.Fatalf("requests = %d, want 1", len(queries))
	}
	want := map[string]string{
		"include[0]":             "service",
		"include[1]":             "currentTicket",
		"include[2]":             "tags",
		"include[3][model]":      "customFieldValues",
		"include[3][include][0]": "customField",
		"formatCustomFields":     "true",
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
}

func TestGetOfAnEmptyContactMakesEveryOptionalPartNull(t *testing.T) {
	got, err := getContact(t, `{"id":"c1","serviceId":"s1"}`)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want := contact.Contact{
		ID:           "c1",
		Type:         ptr(contact.TypeIndividual), // no flag: each is false
		Service:      &contact.Ref{ID: "s1"},
		Tags:         []contact.Tag{},
		CustomFields: []contact.CustomField{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetTellsTheContactTypeFromItsFlags(t *testing.T) {
	for flags, want := range map[string]contact.Type{
		`"isMe":false,"isGroup":true`:                      contact.TypeGroup,
		`"isMe":false,"isGroup":false,"isBroadcast":true`:  contact.TypeBroadcast,
		`"isMe":false,"isGroup":false,"isBroadcast":false`: contact.TypeIndividual,
		`"isMe":true`:                contact.TypeSelf,
		`"isMe":true,"isGroup":true`: contact.TypeSelf,
		`"isMe":false,"isGroup":true,"isBroadcast":true`: contact.TypeGroup,
	} {
		got, err := getContact(t, `{"id":"c1",`+flags+`}`)
		if err != nil {
			t.Fatalf("Get(%s): %v", flags, err)
		}
		if got.Type == nil || *got.Type != want {
			t.Errorf("Get(%s).Type = %v, want %q", flags, got.Type, want)
		}
	}
}

func TestGetPrintsAnUnknownEnumValueInline(t *testing.T) {
	got, err := getContact(t, `{"id":"c1","status":"busy","origin":"chatgpt",`+
		`"dataBlock":{"level":7},"customFields":{"X":{"name":"X","type":"color","value":"red"}}}`)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status == nil || *got.Status != "unknown{busy}" {
		t.Errorf("Status = %v, want unknown{busy}", got.Status)
	}
	if got.Origin == nil || *got.Origin != "unknown{chatgpt}" {
		t.Errorf("Origin = %v, want unknown{chatgpt}", got.Origin)
	}
	if got.Block == nil || got.Block.Level == nil || *got.Block.Level != "unknown{7}" {
		t.Errorf("Block = %s, want level unknown{7}", dump(got.Block))
	}
	if len(got.CustomFields) != 1 || got.CustomFields[0].Type == nil || *got.CustomFields[0].Type != "unknown{color}" {
		t.Errorf("CustomFields = %s, want type unknown{color}", dump(got.CustomFields))
	}
}

func TestGetOfAnEmptyBodyIsNotFound(t *testing.T) {
	for _, body := range []string{"", "  \n", "null"} {
		_, err := getContact(t, body)
		if !errors.Is(err, digisac.ErrNotFound) {
			t.Errorf("Get(%q) err = %v, want it to wrap ErrNotFound", body, err)
		}
	}
}

func TestGetOfAContactWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	_, err := getContact(t, `{"name":"Maria"}`)
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

func TestGetPrintsAnAbsentOrNullEnumAsNull(t *testing.T) {
	for _, body := range []string{
		`{"id":"c1","customFields":{"X":{"name":"X","value":"red"}}}`,
		`{"id":"c1","status":null,"origin":null,"dataBlock":{"level":null},"customFields":{"X":{"name":"X","type":null,"value":"red"}}}`,
	} {
		got, err := getContact(t, body)
		if err != nil {
			t.Fatalf("Get(%s): %v", body, err)
		}
		if got.Status != nil || got.Origin != nil || got.Block != nil && got.Block.Level != nil {
			t.Errorf("Get(%s) status, origin, block = %v, %v, %s; want null", body, got.Status, got.Origin, dump(got.Block))
		}
		if len(got.CustomFields) != 1 || got.CustomFields[0].Type != nil {
			t.Errorf("Get(%s) custom fields = %s, want a null type", body, dump(got.CustomFields))
		}
	}
}

func TestGetPrintsAMalformedTimestampAsNullAndTheRestAsUsual(t *testing.T) {
	got, err := getContact(t, `{"id":"c1","name":"Maria","createdAt":"yesterday","updatedAt":"2026-02-01T12:00:00Z",`+
		`"archivedAt":"soon","acceptedTermAt":"x","hsmExpirationTime":"x",`+
		`"dataBlock":{"date":"x","description":"spam"},"data":{"groupSyncedAt":"x","groupSettings":{"description":"g"}}}`)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.CreatedAt != nil || got.ArchivedAt != nil || got.AcceptedTermAt != nil || got.HSMExpiresAt != nil ||
		got.Block.At != nil || got.Group.SyncedAt != nil {
		t.Errorf("Get = %s, want every malformed timestamp null", dump(got))
	}
	if got.Name == nil || *got.Name != "Maria" || !reflect.DeepEqual(got.UpdatedAt, at("2026-02-01T12:00:00Z")) ||
		got.Block.Description == nil || got.Group.Description == nil {
		t.Errorf("Get = %s, want the rest of the contact as usual", dump(got))
	}
}

func TestGetPrintsAValueOfTheWrongJSONTypeAsNullAndTheRestAsUsual(t *testing.T) {
	got, err := getContact(t, `{"id":"c1","name":["Maria"],"internalName":"Mary","unread":"3","visible":"yes",`+
		`"status":5,"origin":{},"currentTicketId":7,"serviceId":"s1",`+
		`"data":{"number":5511,"email":"m@example.com","info":{"phoneNumbers":["+55"],"city":"Sao Paulo"}},`+
		`"dataBlock":"blocked","tags":"VIP","customFields":{"X":{"name":"X","type":["list"],"value":"red"}}}`)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want := contact.Contact{
		ID:           "c1",
		InternalName: ptr("Mary"),
		Type:         ptr(contact.TypeIndividual), // no flag: each is false
		Email:        ptr("m@example.com"),
		Service:      &contact.Ref{ID: "s1"},
		Info:         &contact.Info{City: ptr("Sao Paulo")},
		Tags:         []contact.Tag{},
		CustomFields: []contact.CustomField{{Name: "X", Value: json.RawMessage(`"red"`)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get =\n%s\nwant\n%s", dump(got), dump(want))
	}
}

func TestGetOfAnIDOfTheWrongJSONTypeIsAnUnexpectedResponse(t *testing.T) {
	_, err := getContact(t, `{"id":7,"name":"Maria"}`)
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

func TestGetPassesTheClientSentinelsThrough(t *testing.T) {
	svc, _ := newService(t, testutil.Routes{})
	_, err := svc.Get(context.Background(), "c1")
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Errorf("err = %v, want it to wrap ErrNotFound", err)
	}
}

// The API leaves a false flag out, so an absent isMe, isGroup or
// isBroadcast is false; only an explicit null leaves the type null.
func TestGetReadsAnAbsentTypeFlagAsFalse(t *testing.T) {
	for flags, want := range map[string]*contact.Type{
		``:                                   ptr(contact.TypeIndividual),
		`,"isMe":false`:                      ptr(contact.TypeIndividual),
		`,"isMe":false,"isGroup":false`:      ptr(contact.TypeIndividual),
		`,"isGroup":true`:                    ptr(contact.TypeGroup),
		`,"isBroadcast":true`:                ptr(contact.TypeBroadcast),
		`,"isMe":false,"isBroadcast":null`:   nil,
		`,"isMe":null,"isGroup":false`:       nil,
		`,"isGroup":null,"isBroadcast":true`: nil,
	} {
		got, err := getContact(t, `{"id":"c1"`+flags+`}`)
		if err != nil {
			t.Fatalf("Get(%s): %v", flags, err)
		}
		if !reflect.DeepEqual(got.Type, want) {
			t.Errorf("Get(%s).Type = %v, want %v", flags, dump(got.Type), dump(want))
		}
	}
}
