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

// A Where reaches the API as its where query: where[col] for each
// condition.
func TestListContactsSendsTheWhereItIsGiven(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{"/api/v1/contacts": {"1": `{"data":[],"lastPage":1}`}})
	where := []digisac.Cond{digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "true")}
	_, err := newClient(t, srv.URL, nil).ListContacts(context.Background(), digisac.ListContactsParams{
		PageParams: digisac.PageParams{Page: 1, PerPage: 15}, Where: where,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := url.Values{}
	for k, v := range srv.RequestedQueries("/api/v1/contacts")[0] {
		if strings.HasPrefix(k, "where[") {
			got[k] = v
		}
	}
	want := url.Values{"where[isMe]": {"false"}, "where[isGroup]": {"true"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("where = %v, want %v", got, want)
	}
}

// Keeps evaluates a Where as the API's SQL does: a comparison with NULL is
// unknown, and a row is kept only when the where is true. A flag the API
// leaves out is false; a value of the wrong JSON type equals no value.
func TestKeepsReadsAContactsFlags(t *testing.T) {
	individual := digisac.Where{All: []digisac.Cond{
		digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "false"), digisac.Eq(digisac.ColumnIsBroadcast, "false"),
	}}
	for body, want := range map[string]bool{
		`{"isMe":false,"isGroup":false,"isBroadcast":false}`: true,
		`{}`:                   true,
		`{"isGroup":true}`:     false,
		`{"isBroadcast":null}`: false,
		`{"isMe":"no"}`:        false,
	} {
		var c digisac.Contact
		if err := json.Unmarshal([]byte(body), &c); err != nil {
			t.Fatal(err)
		}
		if got := individual.Keeps(c); got != want {
			t.Errorf("Keeps(%s) = %v, want %v", body, got, want)
		}
	}
	if !(digisac.Where{}).Keeps(digisac.Contact{}) {
		t.Error("an empty Where keeps nothing, want all")
	}
}
