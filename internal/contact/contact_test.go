package contact_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/schema"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const contactPath = "/api/v1/contacts/7f8c2b1e-0000-4000-8000-000000000001"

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
	return svc.Get(context.Background(), "7f8c2b1e-0000-4000-8000-000000000001")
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
		Name:                 testutil.Ptr("Maria"),
		InternalName:         testutil.Ptr("Maria (billing)"),
		AlternativeName:      testutil.Ptr("Mary"),
		Type:                 testutil.Ptr(contact.TypeIndividual),
		Phone:                testutil.Ptr("5511900000000"),
		Email:                testutil.Ptr("maria@example.com"),
		Handle:               testutil.Ptr("5511900000000@c.us"),
		Service:              &schema.Ref{ID: "s1", Name: testutil.Ptr("Support WhatsApp")},
		CurrentTicket:        &schema.TicketRef{ID: "t1", Protocol: testutil.Ptr("2026020100001")},
		LastMessageAt:        testutil.At("2026-02-01T12:00:00Z"),
		LastContactMessageAt: testutil.At("2026-02-01T14:59:00Z"),
		Unread:               testutil.Ptr(3),
		Archived:             true,
		Visible:              testutil.Ptr(true),
		ArchivedAt:           testutil.At("2026-01-25T00:00:00Z"),
		CreatedAt:            testutil.At("2025-12-01T00:00:00Z"),
		UpdatedAt:            testutil.At("2026-02-01T12:00:00Z"),
		LastMessage:          &schema.MessageRef{ID: "m1"},
		Status:               testutil.Ptr(contact.StatusOnline),
		Origin:               &origin,
		Saved:                testutil.Ptr(true),
		HadChat:              testutil.Ptr(true),
		Silenced:             testutil.Ptr(true),
		Unsubscribed:         testutil.Ptr(false),
		BotRunning:           testutil.Ptr(true),
		Note:                 testutil.Ptr("VIP"),
		AcceptedTermAt:       testutil.At("2026-01-01T00:00:00Z"),
		HSMExpiresAt:         testutil.At("2026-02-02T12:00:00Z"),
		DefaultUser:          &schema.Ref{ID: "u1"},
		DefaultDepartment:    &schema.Ref{ID: "d1"},
		Person:               &schema.Ref{ID: "p1"},
		Block: &contact.Block{
			Blocked: testutil.Ptr(true), Level: &level, ByUser: &schema.Ref{ID: "u9"},
			At: testutil.At("2026-01-20T08:00:00Z"), Description: testutil.Ptr("spam"),
		},
		Info: &contact.Info{
			Birthday: testutil.Ptr("1990-01-02"), CPF: testutil.Ptr("000.000.000-00"), RG: testutil.Ptr("00.000.000-0"),
			Gender: testutil.Ptr("f"), Email: testutil.Ptr("maria@work.example.com"), Phones: testutil.Ptr("+55 11 90000-0000"),
			City: testutil.Ptr("Sao Paulo"), State: testutil.Ptr("SP"), Company: testutil.Ptr("Example Ltd"),
		},
		WhatsApp: &contact.WhatsApp{
			LID: testutil.Ptr("123@lid"), JID: testutil.Ptr("5511900000000@s.whatsapp.net"),
			ValidPhone: testutil.Ptr("5511900000000"), Valid: testutil.Ptr(true),
		},
		Group: &contact.Group{
			Description: testutil.Ptr("Group about things"), InviteURL: testutil.Ptr("https://chat.example.com/x"),
			OnlyAdminCanSend: testutil.Ptr(true), OnlyAdminCanEdit: testutil.Ptr(false),
			OnlyAdminCanAddMembers: testutil.Ptr(true), OnlyAdminCanApproveMembers: testutil.Ptr(false),
			SyncedAt: testutil.At("2026-01-05T10:00:00Z"),
		},
		Tags: []contact.Tag{{ID: "g1", Name: testutil.Ptr("VIP")}},
		CustomFields: []contact.CustomField{
			{Name: "Contract", Type: testutil.Ptr(contact.CustomFieldTypeDateRange), Value: json.RawMessage(`{"start": "2026-01-01", "end": "2026-12-31"}`)},
			{Name: "Plan", Type: testutil.Ptr(contact.CustomFieldTypeList), Value: json.RawMessage(`"gold"`)},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get =\n%s\nwant\n%s", testutil.Dump(got), testutil.Dump(want))
	}
}

func TestGetAsksForTheServiceTicketTagsAndCustomFields(t *testing.T) {
	svc, srv := newService(t, testutil.Routes{contactPath: {"": fullContact}})
	if _, err := svc.Get(context.Background(), "7f8c2b1e-0000-4000-8000-000000000001"); err != nil {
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
		Type:         testutil.Ptr(contact.TypeIndividual), // no flag: each is false
		Service:      &schema.Ref{ID: "s1"},
		Tags:         []contact.Tag{},
		CustomFields: []contact.CustomField{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get =\n%s\nwant\n%s", testutil.Dump(got), testutil.Dump(want))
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
		t.Errorf("Block = %s, want level unknown{7}", testutil.Dump(got.Block))
	}
	if len(got.CustomFields) != 1 || got.CustomFields[0].Type == nil || *got.CustomFields[0].Type != "unknown{color}" {
		t.Errorf("CustomFields = %s, want type unknown{color}", testutil.Dump(got.CustomFields))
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
			t.Errorf("Get(%s) status, origin, block = %v, %v, %s; want null", body, got.Status, got.Origin, testutil.Dump(got.Block))
		}
		if len(got.CustomFields) != 1 || got.CustomFields[0].Type != nil {
			t.Errorf("Get(%s) custom fields = %s, want a null type", body, testutil.Dump(got.CustomFields))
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
		t.Errorf("Get = %s, want every malformed timestamp null", testutil.Dump(got))
	}
	if got.Name == nil || *got.Name != "Maria" || !reflect.DeepEqual(got.UpdatedAt, testutil.At("2026-02-01T12:00:00Z")) ||
		got.Block.Description == nil || got.Group.Description == nil {
		t.Errorf("Get = %s, want the rest of the contact as usual", testutil.Dump(got))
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
		InternalName: testutil.Ptr("Mary"),
		Type:         testutil.Ptr(contact.TypeIndividual), // no flag: each is false
		Email:        testutil.Ptr("m@example.com"),
		Service:      &schema.Ref{ID: "s1"},
		Info:         &contact.Info{City: testutil.Ptr("Sao Paulo")},
		Tags:         []contact.Tag{},
		CustomFields: []contact.CustomField{{Name: "X", Value: json.RawMessage(`"red"`)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get =\n%s\nwant\n%s", testutil.Dump(got), testutil.Dump(want))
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
	_, err := svc.Get(context.Background(), "7f8c2b1e-0000-4000-8000-000000000001")
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Errorf("err = %v, want it to wrap ErrNotFound", err)
	}
}

// An id that is not a UUID never reaches the API: "exists" would otherwise
// hit GET /contacts/exists, a route the CLI does not call.
func TestGetRefusesAnIDThatIsNotAUUID(t *testing.T) {
	for _, id := range []string{"exists", "", "c1", "../me", "7f8c2b1e-0000-4000-8000-00000000000g"} {
		svc, srv := newService(t, testutil.Routes{})
		_, err := svc.Get(context.Background(), id)
		if !errors.Is(err, digisac.ErrInvalidID) {
			t.Errorf("Get(%q) err = %v, want ErrInvalidID", id, err)
		}
		if q := srv.RequestedQueries("/api/v1/contacts/" + id); len(q) != 0 {
			t.Errorf("Get(%q) sent %d requests, want none", id, len(q))
		}
	}
}

func TestGetTakesTheCurrentTicketIDFromTheIncludedTicket(t *testing.T) {
	for name, ids := range map[string]string{
		"absent":    ``,
		"malformed": `"currentTicketId":7,`,
	} {
		got, err := getContact(t, `{"id":"c1",`+ids+`"currentTicket":{"id":"t1","protocol":"2026-1"}}`)
		if err != nil {
			t.Fatalf("%s: Get: %v", name, err)
		}
		want := &schema.TicketRef{ID: "t1", Protocol: testutil.Ptr("2026-1")}
		if !reflect.DeepEqual(got.CurrentTicket, want) {
			t.Errorf("%s currentTicketId: CurrentTicket = %s, want %s", name, testutil.Dump(got.CurrentTicket), testutil.Dump(want))
		}
	}
}

func TestGetKeepsAnUnknownBlockStatusNull(t *testing.T) {
	for _, block := range []string{``, `"block":null,`, `"block":"yes",`} {
		got, err := getContact(t, `{"id":"c1",`+block+`"dataBlock":{"level":3}}`)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if got.Block == nil || got.Block.Blocked != nil {
			t.Errorf("%s: Block = %s, want blocked null beside the level", block, testutil.Dump(got.Block))
		}
	}
}
