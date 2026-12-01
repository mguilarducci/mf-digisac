package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// absent marks a key the record leaves out.
type absent struct{}

// sampleRecords are message records with a NULL, an absent key or a full
// set in each column the classification reads, with the kind each noun's
// table gives them: the one noun whose get finds the record and whose list
// keeps it, or none, which the Timeline prints as unknown{<raw type>}.
var sampleRecords = map[string]struct {
	rec  map[string]any
	kind activity.Kind
}{
	"a complete Message":               {map[string]any{"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": false}, activity.KindMessage},
	"isComment null":                   {map[string]any{"isComment": nil, "type": "chat"}, "unknown{chat}"},
	"isComment absent":                 {map[string]any{"isComment": absent{}, "type": "chat"}, activity.KindMessage},
	"type null":                        {map[string]any{"isComment": false, "type": nil}, "unknown{}"},
	"type absent":                      {map[string]any{"isComment": false, "type": absent{}}, activity.KindMessage},
	"type of the wrong JSON type":      {map[string]any{"isComment": false, "type": 7}, activity.KindMessage},
	"a Comment of type null":           {map[string]any{"isComment": true, "type": nil}, "unknown{}"},
	"a Comment with no type":           {map[string]any{"isComment": true, "type": absent{}}, activity.KindComment},
	"a Comment of isComment null":      {map[string]any{"isComment": nil, "type": "comment"}, activity.KindComment},
	"a Comment by its mark":            {map[string]any{"isComment": true, "type": "chat"}, activity.KindComment},
	"a Comment by its type":            {map[string]any{"isComment": false, "type": "comment"}, activity.KindComment},
	"a Comment by its type, no mark":   {map[string]any{"isComment": absent{}, "type": "comment"}, activity.KindComment},
	"an Event of isComment null":       {map[string]any{"isComment": nil, "type": "summary"}, activity.KindEvent},
	"an Event marked as a Comment":     {map[string]any{"isComment": true, "type": "ticket", "data": map[string]any{"ticketOpen": true}}, activity.KindEvent},
	"a bot step":                       {map[string]any{"type": "bot_action"}, activity.KindEvent},
	"a bot step marked as a Comment":   {map[string]any{"isComment": true, "type": "bot_action"}, activity.KindEvent},
	"isFromBot null":                   {map[string]any{"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": nil}, activity.KindMessage},
	"isFromMe absent":                  {map[string]any{"isComment": false, "type": "chat", "isFromBot": false}, activity.KindMessage},
	"from the Account, isFromBot null": {map[string]any{"isComment": false, "type": "chat", "isFromMe": true, "isFromBot": nil}, activity.KindMessage},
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
// only, and the Timeline prints it as that kind. The lists send the same
// tables as their where (see each list's query test).
func TestEachNounsTableClassifiesTheSampleRecords(t *testing.T) {
	ctx := context.Background()
	for name, tc := range sampleRecords {
		t.Run(name, func(t *testing.T) {
			body := recordJSON(t, tc.rec)
			svc, _ := newService(t, testutil.Routes{
				"/api/v1/messages/7f8c2b1e-0000-4000-8000-000000000012": {"": body},
				messagesPath: {"1": `{"data":[` + body + `],"lastPage":1}`},
			})
			_, mErr := svc.GetMessage(ctx, "7f8c2b1e-0000-4000-8000-000000000012")
			_, cErr := svc.GetComment(ctx, "7f8c2b1e-0000-4000-8000-000000000012")
			_, eErr := svc.GetEvent(ctx, "7f8c2b1e-0000-4000-8000-000000000012")
			for kind, err := range map[activity.Kind]error{activity.KindMessage: mErr, activity.KindComment: cErr, activity.KindEvent: eErr} {
				if err != nil && !errors.Is(err, digisac.ErrNotFound) {
					t.Fatalf("get %s: %v", kind, err)
				}
				if found := err == nil; found != (kind == tc.kind) {
					t.Errorf("get %s finds it = %v, want %v (it is %s)", kind, found, !found, tc.kind)
				}
			}
			q, err := scoped(window, contactID, "").ResolveTimeline(time.Now())
			if err != nil {
				t.Fatal(err)
			}
			page, err := svc.Timeline(ctx, q)
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("Timeline = %v, %v; want one item", page.Items, err)
			}
			if got := page.Items[0].Kind(); got != tc.kind {
				t.Errorf("Timeline kind = %q, want %q", got, tc.kind)
			}
		})
	}
}
