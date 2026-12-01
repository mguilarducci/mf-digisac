package contact_test

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// flagWhere reads a where key on one flag: where[isMe], where[isGroup] or
// where[isBroadcast].
var flagWhere = regexp.MustCompile(`^where\[(isMe|isGroup|isBroadcast)\]$`)

// sqlKeepsByType reports whether the API, evaluating the type flags of q's
// where as SQL does, keeps rec: flag = value is unknown for a NULL (absent or
// null) flag, and a where keeps a row only when every comparison is true.
// Any other where key fails the test, so the type filter never grows past
// what this reads. An absent flag is false: the API leaves a false flag out.
func sqlKeepsByType(t *testing.T, q map[string][]string, rec map[string]any) bool {
	t.Helper()
	for key, vals := range q {
		if len(key) < 6 || key[:6] != "where[" {
			continue
		}
		m := flagWhere.FindStringSubmatch(key)
		if m == nil {
			t.Fatalf("where key %s is not one this evaluator reads", key)
		}
		raw, present := rec[m[1]]
		if !present {
			raw = false
		}
		v, ok := raw.(bool)
		if !ok || strconv.FormatBool(v) != vals[0] {
			return false // false or unknown: the row is not kept
		}
	}
	return true
}

// absentFlag marks a flag the record leaves out.
type absentFlag struct{}

// typeRecords are contacts with each mix of set, absent and null type
// flags, by name.
var typeRecords = map[string]map[string]any{
	"an individual":               {"isMe": false, "isGroup": false, "isBroadcast": false},
	"self":                        {"isMe": true, "isGroup": nil, "isBroadcast": nil},
	"a group":                     {"isMe": false, "isGroup": true, "isBroadcast": nil},
	"a broadcast":                 {"isMe": false, "isGroup": false, "isBroadcast": true},
	"isMe null":                   {"isMe": nil, "isGroup": true, "isBroadcast": false},
	"isMe absent":                 {"isMe": absentFlag{}, "isGroup": false, "isBroadcast": false},
	"isGroup null":                {"isMe": false, "isGroup": nil, "isBroadcast": false},
	"isBroadcast null":            {"isMe": false, "isGroup": false, "isBroadcast": nil},
	"isBroadcast absent":          {"isMe": false, "isGroup": false, "isBroadcast": absentFlag{}},
	"every flag null":             {"isMe": nil, "isGroup": nil, "isBroadcast": nil},
	"a group with isMe of a type": {"isMe": "no", "isGroup": true, "isBroadcast": false},
}

// The API filters contacts list --type with SQL, where a comparison with
// NULL keeps no row, and the domain tells a Contact's type by the same
// rule: the type it prints is the one --type filter that keeps it, or null
// when none does. get still returns the Contact: a type is a field of a
// resource, not what makes it one.
func TestTheTypeAContactPrintsIsTheOneTypeFilterThatKeepsIt(t *testing.T) {
	ctx := context.Background()
	wheres := map[contact.Type]map[string][]string{}
	for _, typ := range contact.ValidTypes() {
		_, queries, err := list(t, map[string]string{"1": `{"data":[],"lastPage":1}`}, contact.ListParams{Type: typ})
		if err != nil || len(queries) != 1 {
			t.Fatalf("list --type %s: %v, %d queries", typ, err, len(queries))
		}
		wheres[typ] = queries[0]
	}
	for name, rec := range typeRecords {
		t.Run(name, func(t *testing.T) {
			sent := map[string]any{"id": "c1", "name": "Maria"}
			for k, v := range rec {
				if _, ok := v.(absentFlag); !ok {
					sent[k] = v
				}
			}
			body, err := json.Marshal(sent)
			if err != nil {
				t.Fatal(err)
			}
			svc, _ := newService(t, testutil.Routes{contactPath: {"": string(body)}})
			c, err := svc.Get(ctx, "c1")
			if err != nil {
				t.Fatalf("Get: %v, want the Contact whatever its flags", err)
			}
			var kept []contact.Type
			for typ, where := range wheres {
				if sqlKeepsByType(t, where, sent) {
					kept = append(kept, typ)
				}
			}
			if len(kept) > 1 {
				t.Fatalf("filters %v all keep it, want at most one", kept)
			}
			switch {
			case len(kept) == 0 && c.Type != nil:
				t.Errorf("type = %q, want null: no --type filter keeps it", *c.Type)
			case len(kept) == 1 && (c.Type == nil || *c.Type != kept[0]):
				t.Errorf("type = %v, want %q, the --type filter that keeps it", c.Type, kept[0])
			}
		})
	}
}
