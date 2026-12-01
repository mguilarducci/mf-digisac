package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// tri is a value of SQL's three-valued logic: a comparison with NULL is
// unknown, and a where keeps a row only when it is true.
type tri int

const (
	triFalse tri = iota
	triUnknown
	triTrue
)

func triOf(b bool) tri {
	if b {
		return triTrue
	}
	return triFalse
}

func (a tri) and(b tri) tri { return min(a, b) }
func (a tri) or(b tri) tri  { return max(a, b) }

// flags are the columns the API leaves out when false.
var flags = map[string]bool{"isComment": true, "isFromMe": true, "isFromBot": true}

// eq is column = want, unknown when the record's column is NULL: null, or
// absent for a column that is no flag. An absent flag is false.
func eq(rec map[string]any, column, want string) tri {
	v, ok := rec[column]
	if !ok && flags[column] {
		v = false
	}
	if v == nil {
		return triUnknown
	}
	switch v := v.(type) {
	case bool:
		return triOf(strconv.FormatBool(v) == want)
	case string:
		return triOf(v == want)
	default:
		return triOf(false)
	}
}

// in is column IN list: unknown when the column is NULL.
func in(rec map[string]any, column string, list []string) tri {
	r := triFalse
	for _, want := range list {
		r = r.or(eq(rec, column, want))
	}
	return r
}

// whereKey reads a where key: where[col], where[col][$in|$notIn][i] or
// where[$or][i][col].
var whereKey = regexp.MustCompile(`^where\[([^\]]+)\](?:\[([^\]]+)\])?(?:\[([^\]]+)\])?$`)

// sqlKeeps reports whether the API, evaluating q's where as SQL does
// (Sequelize on Postgres), keeps rec. The scope and window keys are taken
// as matched; any other where key fails the test, so the where never grows
// past what this evaluates.
func sqlKeeps(t *testing.T, q url.Values, rec map[string]any) bool {
	t.Helper()
	keep := triTrue
	ors := triFalse
	hasOr := false
	type list struct{ column, op string }
	lists := map[list][]string{}
	for key, vals := range q {
		m := whereKey.FindStringSubmatch(key)
		if m == nil {
			continue
		}
		v := vals[0]
		switch {
		case m[1] == "contactId", m[1] == "ticketId", m[1] == "timestamp":
		case m[1] == "$or":
			hasOr = true
			ors = ors.or(eq(rec, m[3], v))
		case m[2] == "$in" || m[2] == "$notIn":
			l := list{m[1], m[2]}
			lists[l] = append(lists[l], v)
		case m[2] == "":
			keep = keep.and(eq(rec, m[1], v))
		default:
			t.Fatalf("where key %s is not one this evaluator reads", key)
		}
	}
	if hasOr {
		keep = keep.and(ors)
	}
	for l, values := range lists {
		r := in(rec, l.column, values)
		if l.op == "$notIn" {
			r = map[tri]tri{triTrue: triFalse, triFalse: triTrue, triUnknown: triUnknown}[r]
		}
		keep = keep.and(r)
	}
	return keep == triTrue
}

// absent marks a key the record leaves out: NULL for type, false for a
// flag.
type absent struct{}

// nullRecords are message records with a NULL (absent or null) in a column
// a where reads, beside complete ones, by name.
var nullRecords = map[string]map[string]any{
	"a complete Message":               {"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": false},
	"isComment null":                   {"isComment": nil, "type": "chat", "isFromMe": false, "isFromBot": false},
	"isComment absent":                 {"isComment": absent{}, "type": "chat", "isFromMe": false, "isFromBot": false},
	"type null":                        {"isComment": false, "type": nil, "isFromMe": false, "isFromBot": false},
	"type absent":                      {"isComment": false, "type": absent{}, "isFromMe": false, "isFromBot": false},
	"a Comment of type null":           {"isComment": true, "type": nil},
	"a Comment of isComment null":      {"isComment": nil, "type": "comment"},
	"a Comment by its mark":            {"isComment": true, "type": "chat"},
	"a Comment by its type":            {"isComment": false, "type": "comment"},
	"an Event of isComment null":       {"isComment": nil, "type": "summary"},
	"an Event marked as a Comment":     {"isComment": true, "type": "ticket", "data": map[string]any{"ticketOpen": true}},
	"isFromBot null":                   {"isComment": false, "type": "chat", "isFromMe": false, "isFromBot": nil},
	"isFromMe null":                    {"isComment": false, "type": "chat", "isFromMe": nil, "isFromBot": false},
	"isFromMe absent":                  {"isComment": false, "type": "chat", "isFromMe": absent{}, "isFromBot": false},
	"from a bot, isFromMe null":        {"isComment": false, "type": "chat", "isFromMe": nil, "isFromBot": true},
	"from a User":                      {"isComment": false, "type": "chat", "isFromMe": true, "isFromBot": false},
	"from the Account, isFromBot null": {"isComment": false, "type": "chat", "isFromMe": true, "isFromBot": nil},
}

// recordJSON is rec as the API sends it, with an id and a timestamp, and
// without the keys rec marks absent.
func recordJSON(t *testing.T, rec map[string]any) (string, map[string]any) {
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
	return string(b), out
}

// listQuery is the query the domain sends for the first page of a list.
func listQuery(t *testing.T, list func(activity.Service, activity.ListParams) error) url.Values {
	t.Helper()
	svc, srv := newService(t, testutil.Routes{messagesPath: {"1": `{"data":[],"lastPage":1}`}})
	if err := list(svc, scoped(window, "c1", "")); err != nil {
		t.Fatal(err)
	}
	qs := srv.RequestedQueries(messagesPath)
	if len(qs) != 1 {
		t.Fatalf("queries = %v, want 1", qs)
	}
	return qs[0]
}

// The API filters a list with SQL, where a comparison with NULL keeps no
// row, and the domain classifies a record read alone by the same rule: so a
// record a list leaves out is not_found on get and an unknown-kind item on
// the Timeline, and an author filter keeps only Messages whose author is of
// that kind (all of them when isFromMe and isFromBot are set).
func TestEveryListAndGetAgreeOnRecordsWithNulls(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	messages := listQuery(t, func(s activity.Service, p activity.ListParams) error {
		q, err := activity.MessageListParams{ListParams: p}.Resolve(now)
		if err == nil {
			_, err = s.ListMessages(ctx, q)
		}
		return err
	})
	comments := listQuery(t, func(s activity.Service, p activity.ListParams) error {
		q, err := p.ResolveComments(now)
		if err == nil {
			_, err = s.ListComments(ctx, q)
		}
		return err
	})
	events := listQuery(t, func(s activity.Service, p activity.ListParams) error {
		q, err := p.ResolveEvents(now)
		if err == nil {
			_, err = s.ListEvents(ctx, q)
		}
		return err
	})
	byAuthor := map[activity.AuthorFilter]url.Values{}
	for _, a := range activity.ValidAuthorFilters() {
		byAuthor[a] = listQuery(t, func(s activity.Service, p activity.ListParams) error {
			q, err := activity.MessageListParams{ListParams: p, Author: a}.Resolve(now)
			if err == nil {
				_, err = s.ListMessages(ctx, q)
			}
			return err
		})
	}

	for name, rec := range nullRecords {
		t.Run(name, func(t *testing.T) {
			body, sent := recordJSON(t, rec)
			svc, _ := newService(t, testutil.Routes{
				"/api/v1/messages/r1": {"": body},
				messagesPath:          {"1": `{"data":[` + body + `],"lastPage":1}`},
			})
			m, mErr := svc.GetMessage(ctx, "r1")
			_, cErr := svc.GetComment(ctx, "r1")
			_, eErr := svc.GetEvent(ctx, "r1")
			for noun, tc := range map[string]struct {
				where url.Values
				err   error
			}{"messages": {messages, mErr}, "comments": {comments, cErr}, "events": {events, eErr}} {
				listed := sqlKeeps(t, tc.where, sent)
				if tc.err != nil && !errors.Is(tc.err, digisac.ErrNotFound) {
					t.Fatalf("%s get: %v", noun, tc.err)
				}
				if got := tc.err == nil; got != listed {
					t.Errorf("%s: get finds it = %v, list keeps it = %v", noun, got, listed)
				}
			}
			// An author filter keeps only Messages whose author get prints
			// as that kind. The converse holds only when isFromMe and
			// isFromBot are both set: the author kind is never unknown
			// (spec story 59), so a NULL isFromBot prints as not a bot and a
			// NULL isFromMe as the Contact, while the filter's SQL leaves
			// such a row out. That NULL divergence is tracked in #125.
			flagsSet := sent["isFromMe"] != nil && sent["isFromBot"] != nil
			for a, where := range byAuthor {
				listed := sqlKeeps(t, where, sent)
				got := mErr == nil && string(m.Author.Kind) == string(a)
				if listed && !got || got && !listed && flagsSet {
					t.Errorf("--author %s: get's author is %v = %v, list keeps it = %v", a, a, got, listed)
				}
			}

			q, err := scoped(window, "c1", "").ResolveTimeline(now)
			if err != nil {
				t.Fatal(err)
			}
			page, err := svc.Timeline(ctx, q)
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("Timeline = %v, %v; want one item", page.Items, err)
			}
			it := page.Items[0]
			var want activity.Kind
			switch {
			case mErr == nil:
				want = activity.KindMessage
			case cErr == nil:
				want = activity.KindComment
			case eErr == nil:
				want = activity.KindEvent
			default:
				raw, isString := sent["type"].(string)
				if !isString {
					raw = "" // no type: unknown{}
				}
				want = activity.Kind("unknown{" + raw + "}")
				if it.Activity == nil || it.Activity.ID != "r1" {
					t.Errorf("unknown-kind item = %+v, want its base under Activity", it)
				}
			}
			if it.Kind != want {
				t.Errorf("Timeline kind = %q, want %q", it.Kind, want)
			}
		})
	}
}
