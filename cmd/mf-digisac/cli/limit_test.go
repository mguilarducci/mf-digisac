package cli

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// pagedList is a list command and the API path it pages.
type pagedList struct {
	args []string
	path string
}

// pagedLists is every list command, with the flags it needs to run.
var pagedLists = map[string]pagedList{
	"contacts": {[]string{"contacts", "list"}, contactsPath},
	"comments": {append([]string{"comments", "list", "--contact", listContact}, commentsWindow...), messagesPath},
	"events":   {append([]string{"events", "list", "--contact", listContact}, commentsWindow...), messagesPath},
	"messages": {append([]string{"messages", "list", "--contact", listContact}, commentsWindow...), messagesPath},
	"timeline": {append([]string{"timeline", "list", "--contact", listContact}, commentsWindow...), messagesPath},
}

// pagedServer serves one empty page on every list path.
func pagedServer(t *testing.T) *testutil.FakeServer {
	t.Helper()
	empty := map[string]string{"1": `{"data":[],"lastPage":1}`}
	return testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{contactsPath: empty, messagesPath: empty})
}

// --limit is the page size the API gets, whatever it is: the CLI has no
// maximum of its own.
func TestEveryListSendsItsLimitAsThePageSize(t *testing.T) {
	for name, l := range pagedLists {
		for _, limit := range []string{"200", "7", "0", "-1"} {
			t.Run(name+" "+limit, func(t *testing.T) {
				srv := pagedServer(t)
				if _, _, err := run(t, envCredentials(srv), "", append(l.args, "--limit", limit)...); err != nil {
					t.Fatal(err)
				}
				queries := srv.RequestedQueries(l.path)
				if len(queries) != 1 || queries[0].Get("perPage") != limit {
					t.Errorf("queries = %v, want one with perPage=%s", queries, limit)
				}
			})
		}
	}
}

// A list without --limit sends no page size, so the API's own default
// applies.
func TestEveryListWithoutALimitSendsNoPageSize(t *testing.T) {
	for name, l := range pagedLists {
		t.Run(name, func(t *testing.T) {
			srv := pagedServer(t)
			if _, _, err := run(t, envCredentials(srv), "", l.args...); err != nil {
				t.Fatal(err)
			}
			queries := srv.RequestedQueries(l.path)
			if len(queries) != 1 || queries[0].Has("perPage") {
				t.Errorf("queries = %v, want one without perPage", queries)
			}
		})
	}
}

// The page token keeps the page size of the first call: the next page asks
// the API for the same perPage, or for none when the first asked for none.
func TestEveryListsNextPageSendsTheFirstCallsPageSize(t *testing.T) {
	for name, l := range pagedLists {
		for _, limit := range [][]string{{"--limit", "200"}, nil} {
			t.Run(fmt.Sprint(name, limit), func(t *testing.T) {
				page := map[string]string{"1": `{"data":[],"lastPage":2}`, "2": `{"data":[],"lastPage":2}`}
				srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{contactsPath: page, messagesPath: page})
				args := append(slices.Clone(l.args), limit...)
				stdout, _, err := run(t, envCredentials(srv), "", args...)
				if err != nil {
					t.Fatal(err)
				}
				var first struct {
					Next string `json:"next_page_token"`
				}
				if err := json.Unmarshal([]byte(stdout), &first); err != nil || first.Next == "" {
					t.Fatalf("first page = %s (%v), want a next_page_token", stdout, err)
				}
				if _, _, err := run(t, envCredentials(srv), "", append(args, "--page-token", first.Next)...); err != nil {
					t.Fatal(err)
				}
				queries := srv.RequestedQueries(l.path)
				if got := testutil.PageNumbers(queries); !reflect.DeepEqual(got, []string{"1", "2"}) {
					t.Fatalf("pages = %v, want [1 2]", got)
				}
				if !reflect.DeepEqual(queries[1]["perPage"], queries[0]["perPage"]) {
					t.Errorf("page 2 perPage = %v, want page 1's %v", queries[1]["perPage"], queries[0]["perPage"])
				}
			})
		}
	}
}

// A page token holding a page below 1 is still refused, whatever its page
// size.
func TestEveryListRefusesATokenOfAPageBelowOne(t *testing.T) {
	for name, l := range pagedLists {
		for _, page := range []string{"0", "-1"} {
			t.Run(name+" "+page, func(t *testing.T) {
				tok := token(`{"page":` + page + `,"per_page":200,"since":"2026-11-01T00:00:00Z","until":"2026-11-22T00:00:00Z","filters":{}}`)
				got, exit := failure(t, nil, append(slices.Clone(l.args), "--limit", "200", "--page-token", tok)...)
				if got.Error.Code != "usage_error" || exit != 2 || !strings.Contains(got.Error.Message, "invalid --page-token") {
					t.Errorf("error = %+v, exit %d, want usage_error naming --page-token, exit 2", got.Error, exit)
				}
			})
		}
	}
}

// With no lastPage from the API, a page that held items may have a next
// one and an empty page is the last, whatever --limit asked for: the API
// may send fewer items than asked, so a short page proves nothing.
func TestAListWithoutLastPageEndsOnlyOnAnEmptyPage(t *testing.T) {
	for name, tc := range map[string]struct {
		body     string
		limit    []string
		wantNext bool
	}{
		"items, no --limit":         {`{"data":[` + contactBody + `]}`, nil, true},
		"items, fewer than --limit": {`{"data":[` + contactBody + `]}`, []string{"--limit", "200"}, true},
		"empty, no --limit":         {`{"data":[]}`, nil, false},
		"empty, with --limit":       {`{"data":[]}`, []string{"--limit", "200"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			var got struct {
				Next *string `json:"next_page_token"`
			}
			out := listContacts(t, contactsServer(t, map[string]string{"1": tc.body}), tc.limit...)
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatal(err)
			}
			if (got.Next != nil) != tc.wantNext {
				t.Errorf("next_page_token = %v, want one: %v", got.Next, tc.wantNext)
			}
		})
	}
}
