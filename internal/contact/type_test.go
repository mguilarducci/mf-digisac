package contact_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// absentFlag marks a flag the record leaves out.
type absentFlag struct{}

// typeRecords are contacts with each mix of set, absent and null type
// flags, with the type the Type table gives them: the one --type filter
// that keeps the Contact, or null when none does.
var typeRecords = map[string]struct {
	rec  map[string]any
	want *contact.Type
}{
	"an individual":               {map[string]any{"isMe": false, "isGroup": false, "isBroadcast": false}, testutil.Ptr(contact.TypeIndividual)},
	"self":                        {map[string]any{"isMe": true, "isGroup": nil, "isBroadcast": nil}, testutil.Ptr(contact.TypeSelf)},
	"a group":                     {map[string]any{"isMe": false, "isGroup": true, "isBroadcast": nil}, testutil.Ptr(contact.TypeGroup)},
	"a broadcast":                 {map[string]any{"isMe": false, "isGroup": false, "isBroadcast": true}, testutil.Ptr(contact.TypeBroadcast)},
	"isMe null":                   {map[string]any{"isMe": nil, "isGroup": true, "isBroadcast": false}, nil},
	"isMe absent":                 {map[string]any{"isMe": absentFlag{}, "isGroup": false, "isBroadcast": false}, testutil.Ptr(contact.TypeIndividual)},
	"isGroup null":                {map[string]any{"isMe": false, "isGroup": nil, "isBroadcast": false}, nil},
	"isBroadcast null":            {map[string]any{"isMe": false, "isGroup": false, "isBroadcast": nil}, nil},
	"isBroadcast absent":          {map[string]any{"isMe": false, "isGroup": false, "isBroadcast": absentFlag{}}, testutil.Ptr(contact.TypeIndividual)},
	"every flag null":             {map[string]any{"isMe": nil, "isGroup": nil, "isBroadcast": nil}, nil},
	"a group with isMe of a type": {map[string]any{"isMe": "no", "isGroup": true, "isBroadcast": false}, nil},
	"self wins over group":        {map[string]any{"isMe": true, "isGroup": true, "isBroadcast": absentFlag{}}, testutil.Ptr(contact.TypeSelf)},
	"group wins over broadcast":   {map[string]any{"isMe": false, "isGroup": true, "isBroadcast": true}, testutil.Ptr(contact.TypeGroup)},
	"every flag absent":           {map[string]any{"isMe": absentFlag{}, "isGroup": absentFlag{}, "isBroadcast": absentFlag{}}, testutil.Ptr(contact.TypeIndividual)},
	"only isGroup":                {map[string]any{"isMe": absentFlag{}, "isGroup": true, "isBroadcast": absentFlag{}}, testutil.Ptr(contact.TypeGroup)},
	"only isBroadcast":            {map[string]any{"isMe": absentFlag{}, "isGroup": absentFlag{}, "isBroadcast": true}, testutil.Ptr(contact.TypeBroadcast)},
	"isGroup null, a broadcast":   {map[string]any{"isMe": absentFlag{}, "isGroup": nil, "isBroadcast": true}, nil},
}

// The type a Contact prints comes from the type table, one Where per Type.
// The API leaves a false flag out, so an absent flag is false; only an
// explicit null, or a value of the wrong type, leaves the type null. get
// still returns the Contact
// when no type keeps it: a type is a field of a resource, not what makes
// it one.
func TestTheTypeTableTypesTheSampleContacts(t *testing.T) {
	for name, tc := range typeRecords {
		t.Run(name, func(t *testing.T) {
			sent := map[string]any{"id": "c1", "name": "Maria"}
			for k, v := range tc.rec {
				if _, ok := v.(absentFlag); !ok {
					sent[k] = v
				}
			}
			body, err := json.Marshal(sent)
			if err != nil {
				t.Fatal(err)
			}
			svc, _ := newService(t, testutil.Routes{contactPath: {"": string(body)}})
			c, err := svc.Get(context.Background(), "7f8c2b1e-0000-4000-8000-000000000001")
			if err != nil {
				t.Fatalf("Get: %v, want the Contact whatever its flags", err)
			}
			if !reflect.DeepEqual(c.Type, tc.want) {
				t.Errorf("type = %s, want %s", testutil.Dump(c.Type), testutil.Dump(tc.want))
			}
		})
	}
}
