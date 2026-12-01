package digisac_test

import (
	"context"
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
		PageParams: digisac.PageParams{Page: 1, PerPage: new(15)}, ContactID: "c1", Where: where,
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
