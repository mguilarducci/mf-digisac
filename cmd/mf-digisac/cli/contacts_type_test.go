package cli

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

// contactTypeFlags are contacts with each mix of set, false, absent and null
// type flags (an absent key is left out of flags), with the type they print:
// isMe gives self, else isGroup gives group, else isBroadcast gives
// broadcast, else individual. A flag that is absent, null or not a boolean
// counts as false.
var contactTypeFlags = map[string]struct {
	flags string
	want  string
}{
	"every flag false":           {`"isMe": false, "isGroup": false, "isBroadcast": false`, "individual"},
	"every flag absent":          {``, "individual"},
	"every flag null":            {`"isMe": null, "isGroup": null, "isBroadcast": null`, "individual"},
	"self":                       {`"isMe": true, "isGroup": null, "isBroadcast": null`, "self"},
	"self wins over group":       {`"isMe": true, "isGroup": true, "isBroadcast": true`, "self"},
	"a group":                    {`"isMe": false, "isGroup": true, "isBroadcast": false`, "group"},
	"a group with isMe null":     {`"isMe": null, "isGroup": true, "isBroadcast": false`, "group"},
	"a group with isMe absent":   {`"isGroup": true`, "group"},
	"a group with isMe a string": {`"isMe": "no", "isGroup": true`, "group"},
	"group wins over broadcast":  {`"isMe": false, "isGroup": true, "isBroadcast": true`, "group"},
	"a broadcast":                {`"isMe": false, "isGroup": false, "isBroadcast": true`, "broadcast"},
	"a broadcast, isGroup null":  {`"isGroup": null, "isBroadcast": true`, "broadcast"},
	"isBroadcast null":           {`"isMe": false, "isGroup": false, "isBroadcast": null`, "individual"},
}

// contactWithFlags is a contact c1 whose type flags are flags.
func contactWithFlags(flags string) string {
	body := `{"id": "c1", "name": "Maria"`
	if flags != "" {
		body += ", " + flags
	}
	return body + "}"
}

// printedType is the type of the contact stdout prints, as raw JSON.
func printedType(t *testing.T, stdout string) string {
	t.Helper()
	var c struct {
		Type json.RawMessage `json:"type"`
	}
	if err := json.Unmarshal([]byte(stdout), &c); err != nil {
		t.Fatalf("stdout is not a contact: %v\n%s", err, stdout)
	}
	return string(c.Type)
}

func TestContactsGetPrintsTheTypeTheFlagsGive(t *testing.T) {
	for name, tc := range contactTypeFlags {
		t.Run(name, func(t *testing.T) {
			srv := contactServer(t, contactWithFlags(tc.flags))
			stdout, _, err := run(t, envCredentials(srv), "", "contacts", "get", "7f8c2b1e-0000-4000-8000-000000000001")
			if err != nil {
				t.Fatalf("contacts get: %v", err)
			}
			if got, want := printedType(t, stdout), `"`+tc.want+`"`; got != want {
				t.Errorf("type = %s, want %s", got, want)
			}
		})
	}
}

func TestContactsListPrintsTheTypeTheFlagsGive(t *testing.T) {
	for name, tc := range contactTypeFlags {
		t.Run(name, func(t *testing.T) {
			srv := contactsServer(t, map[string]string{"1": `{"data":[` + contactWithFlags(tc.flags) + `],"total":1,"lastPage":1}`})
			var page struct {
				Items []json.RawMessage `json:"items"`
			}
			if err := json.Unmarshal([]byte(listContacts(t, srv)), &page); err != nil {
				t.Fatal(err)
			}
			if len(page.Items) != 1 {
				t.Fatalf("items = %d, want 1", len(page.Items))
			}
			if got, want := printedType(t, string(page.Items[0])), `"`+tc.want+`"`; got != want {
				t.Errorf("type = %s, want %s", got, want)
			}
		})
	}
}

// Each --type sends the API the where of its Type, and nothing else of the
// where.
func TestContactsListTypeSendsThatTypesWhere(t *testing.T) {
	for typ, want := range map[string]map[string]string{
		"self":       {"where[isMe]": "true"},
		"group":      {"where[isMe]": "false", "where[isGroup]": "true"},
		"broadcast":  {"where[isMe]": "false", "where[isGroup]": "false", "where[isBroadcast]": "true"},
		"individual": {"where[isMe]": "false", "where[isGroup]": "false", "where[isBroadcast]": "false"},
	} {
		t.Run(typ, func(t *testing.T) {
			srv := contactsServer(t, map[string]string{"1": contactsPage2})
			listContacts(t, srv, "--type", typ)
			q := srv.RequestedQueries(contactsPath)[0]
			got := map[string]string{}
			for k := range q {
				if strings.HasPrefix(k, "where[") {
					got[k] = strings.Join(q[k], ",")
				}
			}
			if !maps.Equal(got, want) {
				t.Errorf("where = %v, want %v (keys %v)", got, want, slices.Sorted(maps.Keys(q)))
			}
		})
	}
}
