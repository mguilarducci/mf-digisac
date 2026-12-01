package digisac_test

import (
	"context"
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// A Where reaches the API as its where query: All at the top, Any under
// $or, each condition by its operator.
func TestListMessagesSendsTheWhereItIsGiven(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{"/api/v1/messages": {"1": `{"data":[],"lastPage":1}`}})
	where := digisac.Where{
		All: []digisac.Cond{digisac.Eq(digisac.ColumnIsComment, "false"), digisac.NotIn(digisac.ColumnType, "comment", "ticket"), digisac.Eq(digisac.ColumnIsFromBot, "true")},
		Any: []digisac.Cond{digisac.Eq(digisac.ColumnIsFromMe, "true"), digisac.In(digisac.ColumnType, "chat", "ptt")},
	}
	_, err := newClient(t, srv.URL, nil).ListMessages(context.Background(), digisac.ListMessagesParams{
		PageParams: digisac.PageParams{Page: 1, PerPage: 15}, ContactID: "c1", Where: where,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := url.Values{}
	for k, v := range srv.RequestedQueries("/api/v1/messages")[0] {
		if k != "where[contactId]" && k != "where[timestamp][$gte]" && k != "where[timestamp][$lt]" && strings.HasPrefix(k, "where[") {
			got[k] = v
		}
	}
	want := url.Values{
		"where[isComment]":            {"false"},
		"where[type][$notIn][0]":      {"comment"},
		"where[type][$notIn][1]":      {"ticket"},
		"where[isFromBot]":            {"true"},
		"where[$or][0][isFromMe]":     {"true"},
		"where[$or][1][type][$in][0]": {"chat"},
		"where[$or][1][type][$in][1]": {"ptt"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("where = %v, want %v", got, want)
	}
}

// message decodes a wire message record from its JSON.
func message(t *testing.T, body string) digisac.Message {
	t.Helper()
	var m digisac.Message
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// Keeps evaluates a Where as the API's SQL does: a comparison with NULL is
// unknown, NOT IN of NULL too, and a row is kept only when the where is
// true. A flag the API leaves out is false, and a record type it leaves out
// is the empty type; a value of the wrong JSON type equals no value.
func TestKeepsEvaluatesTheWhereAsTheAPIsSQL(t *testing.T) {
	isFalse := digisac.Where{All: []digisac.Cond{digisac.Eq(digisac.ColumnIsComment, "false")}}
	notIn := digisac.Where{All: []digisac.Cond{digisac.NotIn(digisac.ColumnType, "comment")}}
	in := digisac.Where{All: []digisac.Cond{digisac.In(digisac.ColumnType, "chat", "ptt")}}
	either := digisac.Where{Any: []digisac.Cond{digisac.Eq(digisac.ColumnIsComment, "true"), digisac.Eq(digisac.ColumnType, "comment")}}
	both := digisac.Where{
		All: []digisac.Cond{digisac.NotIn(digisac.ColumnType, "ticket")},
		Any: []digisac.Cond{digisac.Eq(digisac.ColumnIsComment, "true"), digisac.Eq(digisac.ColumnType, "comment")},
	}
	for name, tc := range map[string]struct {
		where digisac.Where
		body  string
		want  bool
	}{
		"= false of false":          {isFalse, `{"isComment":false}`, true},
		"= false of true":           {isFalse, `{"isComment":true}`, false},
		"= false of an absent flag": {isFalse, `{}`, true},
		"= false of a null flag":    {isFalse, `{"isComment":null}`, false},
		"= false of a wrong type":   {isFalse, `{"isComment":"no"}`, false},
		"NOT IN of another value":   {notIn, `{"type":"chat"}`, true},
		"NOT IN of a listed value":  {notIn, `{"type":"comment"}`, false},
		"NOT IN of a null":          {notIn, `{"type":null}`, false},
		"NOT IN of an absent type":  {notIn, `{}`, true},
		"NOT IN of a wrong type":    {notIn, `{"type":7}`, true},
		"IN of a listed value":      {in, `{"type":"ptt"}`, true},
		"IN of another value":       {in, `{"type":"image"}`, false},
		"IN of a null":              {in, `{"type":null}`, false},
		"OR, one true":              {either, `{"isComment":false,"type":"comment"}`, true},
		"OR, one true, one NULL":    {either, `{"isComment":null,"type":"comment"}`, true},
		"OR, none true":             {either, `{"isComment":false,"type":"chat"}`, false},
		"AND of OR and NOT IN":      {both, `{"isComment":true,"type":"chat"}`, true},
		"AND with a NULL NOT IN":    {both, `{"isComment":true,"type":null}`, false},
		"an empty Where keeps all":  {digisac.Where{}, `{}`, true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := tc.where.Keeps(message(t, tc.body)); got != tc.want {
				t.Errorf("Keeps(%s) = %v, want %v", tc.body, got, tc.want)
			}
		})
	}
}

// A Contact's type flags are columns too, read by the same rule.
func TestKeepsReadsAContactsFlags(t *testing.T) {
	individual := digisac.Where{All: []digisac.Cond{
		digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "false"), digisac.Eq(digisac.ColumnIsBroadcast, "false"),
	}}
	for body, want := range map[string]bool{
		`{"isMe":false,"isGroup":false,"isBroadcast":false}`: true,
		`{}`:                   true,
		`{"isGroup":true}`:     false,
		`{"isBroadcast":null}`: false,
	} {
		var c digisac.Contact
		if err := json.Unmarshal([]byte(body), &c); err != nil {
			t.Fatal(err)
		}
		if got := individual.Keeps(c); got != want {
			t.Errorf("Keeps(%s) = %v, want %v", body, got, want)
		}
	}
}

// An In or NotIn with no values would send no key, so the API would keep
// every row while Keeps keeps none: it is refused when it is made.
func TestInAndNotInRefuseNoValues(t *testing.T) {
	for name, cond := range map[string]func(digisac.Column, ...string) digisac.Cond{
		"In": digisac.In, "NotIn": digisac.NotIn,
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("%s with no values did not panic", name)
				}
			}()
			cond(digisac.ColumnType)
		})
	}
}
