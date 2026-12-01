package cli

import (
	"encoding/json"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// kindRecordID is the id every sample record is read by.
const kindRecordID = "7f8c2b1e-0000-4000-8000-00000000a1a1"

const kindRecordPath = "/api/v1/messages/" + kindRecordID

// absent marks a key a sample record leaves out.
type absent struct{}

// kindRecords are message records with a null, an absent key or a value in
// each column the kind reads, with the one kind each is: the one noun whose
// get finds it and the kind the Timeline prints it as.
var kindRecords = map[string]struct {
	rec  map[string]any
	kind string
}{
	"a complete Message":             {map[string]any{"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": false}, "message"},
	"isComment null":                 {map[string]any{"isComment": nil, "type": "chat"}, "message"},
	"isComment absent":               {map[string]any{"isComment": absent{}, "type": "chat"}, "message"},
	"type null":                      {map[string]any{"isComment": false, "type": nil}, "message"},
	"type absent":                    {map[string]any{"isComment": false, "type": absent{}}, "message"},
	"type and isComment null":        {map[string]any{"isComment": nil, "type": nil}, "message"},
	"type of the wrong JSON type":    {map[string]any{"isComment": false, "type": 7}, "message"},
	"a Comment of type null":         {map[string]any{"isComment": true, "type": nil}, "comment"},
	"a Comment with no type":         {map[string]any{"isComment": true, "type": absent{}}, "comment"},
	"a Comment of isComment null":    {map[string]any{"isComment": nil, "type": "comment"}, "comment"},
	"a Comment by its mark":          {map[string]any{"isComment": true, "type": "chat"}, "comment"},
	"a Comment by its type":          {map[string]any{"isComment": false, "type": "comment"}, "comment"},
	"a Comment by its type, no mark": {map[string]any{"isComment": absent{}, "type": "comment"}, "comment"},
	"an Event of isComment null":     {map[string]any{"isComment": nil, "type": "summary"}, "event"},
	"an Event marked as a Comment":   {map[string]any{"isComment": true, "type": "ticket", "data": map[string]any{"ticketOpen": true}}, "event"},
	"a bot step":                     {map[string]any{"type": "bot_action"}, "event"},
	"a bot step marked as a Comment": {map[string]any{"isComment": true, "type": "bot_action"}, "event"},
}

// kindRecordJSON is rec as the API sends it, with an id and a timestamp,
// and without the keys rec marks absent.
func kindRecordJSON(t *testing.T, rec map[string]any) string {
	t.Helper()
	out := map[string]any{"id": kindRecordID, "timestamp": "2026-11-20T13:00:00Z"}
	for k, v := range rec {
		if _, ok := v.(absent); !ok {
			out[k] = v
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Every record is exactly one kind: the get of that noun finds it, the
// others answer not_found, and the Timeline prints it as that kind.
func TestEveryRecordIsExactlyOneKindInEachGetAndTheTimeline(t *testing.T) {
	for name, tc := range kindRecords {
		t.Run(name, func(t *testing.T) {
			body := kindRecordJSON(t, tc.rec)
			srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{
				kindRecordPath: {"": body},
				messagesPath:   {"1": `{"data":[` + body + `],"lastPage":1}`},
			})
			for _, noun := range []string{"message", "comment", "event"} {
				_, _, err := run(t, envCredentials(srv), "", noun+"s", "get", kindRecordID)
				if noun == tc.kind {
					if err != nil {
						t.Errorf("%ss get: %v, want it found", noun, err)
					}
					continue
				}
				if err == nil {
					t.Errorf("%ss get found it, want not_found (it is a %s)", noun, tc.kind)
					continue
				}
				if e := AsError(err); e.Code != CodeNotFound || e.ExitCode() != 1 {
					t.Errorf("%ss get: code = %q, exit = %d, want not_found, 1", noun, e.Code, e.ExitCode())
				}
			}
			stdout, _, err := run(t, envCredentials(srv), "", append([]string{"timeline", "list", "--contact", listContact}, timelineWindow...)...)
			if err != nil {
				t.Fatalf("timeline list: %v", err)
			}
			var page struct {
				Items []map[string]json.RawMessage `json:"items"`
			}
			if err := json.Unmarshal([]byte(stdout), &page); err != nil {
				t.Fatalf("decode %q: %v", stdout, err)
			}
			if len(page.Items) != 1 {
				t.Fatalf("items = %s, want one", stdout)
			}
			item := page.Items[0]
			if got := string(item["kind"]); got != `"`+tc.kind+`"` {
				t.Errorf("Timeline kind = %s, want %q", got, tc.kind)
			}
			if _, ok := item[tc.kind]; !ok || len(item) != 2 {
				t.Errorf("Timeline item keys = %s, want kind and %s", stdout, tc.kind)
			}
		})
	}
}

// A get or download of a record of another noun is a bare not_found: the
// message names only the call and the id, with no word on its kind.
func TestGetOrDownloadOfARecordOfAnotherNounIsABareNotFound(t *testing.T) {
	message := `{"id":"` + kindRecordID + `","timestamp":"2026-11-20T13:00:00Z","type":"chat","isComment":false}`
	comment := `{"id":"` + kindRecordID + `","timestamp":"2026-11-20T13:00:00Z","type":"comment","isComment":true}`
	for _, tc := range []struct {
		body string
		args []string
		want string
	}{
		{message, []string{"comments", "get"}, "get comment " + kindRecordID + ": not found"},
		{message, []string{"events", "get"}, "get event " + kindRecordID + ": not found"},
		{comment, []string{"messages", "get"}, "get message " + kindRecordID + ": not found"},
		{comment, []string{"messages", "download", "--dir", t.TempDir()}, "download message " + kindRecordID + ": not found"},
	} {
		srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{kindRecordPath: {"": tc.body}})
		got, exit := failure(t, envCredentials(srv), append(tc.args, kindRecordID)...)
		if got.Error.Code != "not_found" || exit != 1 || got.Error.Message != tc.want {
			t.Errorf("%v: code = %q, exit = %d, message = %q; want not_found, 1, %q", tc.args, got.Error.Code, exit, got.Error.Message, tc.want)
		}
	}
}
