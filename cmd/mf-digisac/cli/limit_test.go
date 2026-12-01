package cli

import (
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
