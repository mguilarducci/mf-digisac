package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// absent marks a key the record leaves out.
type absent struct{}

// sampleRecords are message records with a NULL, an absent key or a full
// set in each column the classification reads, with the kind each noun's
// table gives them: the one noun whose get finds the record and whose list
// keeps it, or none ("").
var sampleRecords = map[string]struct {
	rec  map[string]any
	kind string
}{
	"a complete Message":               {map[string]any{"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": false}, "message"},
	"isComment null":                   {map[string]any{"isComment": nil, "type": "chat"}, ""},
	"isComment absent":                 {map[string]any{"isComment": absent{}, "type": "chat"}, "message"},
	"type null":                        {map[string]any{"isComment": false, "type": nil}, ""},
	"type absent":                      {map[string]any{"isComment": false, "type": absent{}}, "message"},
	"type of the wrong JSON type":      {map[string]any{"isComment": false, "type": 7}, "message"},
	"a Comment of type null":           {map[string]any{"isComment": true, "type": nil}, ""},
	"a Comment with no type":           {map[string]any{"isComment": true, "type": absent{}}, "comment"},
	"a Comment of isComment null":      {map[string]any{"isComment": nil, "type": "comment"}, "comment"},
	"a Comment by its mark":            {map[string]any{"isComment": true, "type": "chat"}, "comment"},
	"a Comment by its type":            {map[string]any{"isComment": false, "type": "comment"}, "comment"},
	"a Comment by its type, no mark":   {map[string]any{"isComment": absent{}, "type": "comment"}, "comment"},
	"an Event of isComment null":       {map[string]any{"isComment": nil, "type": "summary"}, "event"},
	"an Event marked as a Comment":     {map[string]any{"isComment": true, "type": "ticket", "data": map[string]any{"ticketOpen": true}}, "event"},
	"a bot step":                       {map[string]any{"type": "bot_action"}, "event"},
	"a bot step marked as a Comment":   {map[string]any{"isComment": true, "type": "bot_action"}, "event"},
	"isFromBot null":                   {map[string]any{"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": nil}, "message"},
	"isFromMe absent":                  {map[string]any{"isComment": false, "type": "chat", "isFromBot": false}, "message"},
	"from the Account, isFromBot null": {map[string]any{"isComment": false, "type": "chat", "isFromMe": true, "isFromBot": nil}, "message"},
}

// recordJSON is rec as the API sends it, with an id and a timestamp, and
// without the keys rec marks absent.
func recordJSON(t *testing.T, rec map[string]any) string {
	t.Helper()
	out := map[string]any{"id": "r1", "timestamp": "2026-11-20T13:00:00Z", "contactId": "c1"}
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

// Each noun's table classifies a record once: get finds it as its kind
// only. The lists send the same tables as their where (see each list's
// query test).
func TestEachNounsTableClassifiesTheSampleRecords(t *testing.T) {
	ctx := context.Background()
	for name, tc := range sampleRecords {
		t.Run(name, func(t *testing.T) {
			body := recordJSON(t, tc.rec)
			svc, _ := newService(t, testutil.Routes{
				"/api/v1/messages/7f8c2b1e-0000-4000-8000-000000000012": {"": body},
			})
			_, mErr := svc.GetMessage(ctx, "7f8c2b1e-0000-4000-8000-000000000012")
			_, cErr := svc.GetComment(ctx, "7f8c2b1e-0000-4000-8000-000000000012")
			_, eErr := svc.GetEvent(ctx, "7f8c2b1e-0000-4000-8000-000000000012")
			for kind, err := range map[string]error{"message": mErr, "comment": cErr, "event": eErr} {
				if err != nil && !errors.Is(err, digisac.ErrNotFound) {
					t.Fatalf("get %s: %v", kind, err)
				}
				if found := err == nil; found != (kind == tc.kind) {
					t.Errorf("get %s finds it = %v, want %v (it is %q)", kind, found, !found, tc.kind)
				}
			}
		})
	}
}
