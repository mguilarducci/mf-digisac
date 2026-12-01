package cli

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// idCommands is every command that reads one record by the id it is given,
// and the route of that record's collection.
var idCommands = []struct {
	args       []string
	collection string
}{
	{[]string{"contacts", "get"}, "/api/v1/contacts/"},
	{[]string{"comments", "get"}, "/api/v1/messages/"},
	{[]string{"events", "get"}, "/api/v1/messages/"},
	{[]string{"messages", "get"}, "/api/v1/messages/"},
	{[]string{"messages", "download"}, "/api/v1/messages/"},
}

// An id goes into the path of its record's route, so it must be a UUID:
// any other id, which could name another route of the API, is a usage error
// naming it, and no request is made.
func TestAnIDThatIsNotAUUIDIsAUsageError(t *testing.T) {
	for _, id := range []string{"", "exists", "k1", ".", "..", "../me", "a/b", "k?x=1", "k#x"} {
		for _, c := range idCommands {
			srv := fakeDigisac(t)
			got, exit := failure(t, envCredentials(srv), append(c.args, id)...)
			if got.Error.Code != "usage_error" || exit != 2 || !strings.Contains(got.Error.Message, strconv.Quote(id)) {
				t.Errorf("%v %q: code = %q, exit = %d, message %q, want usage_error, 2, naming the id", c.args, id, got.Error.Code, exit, got.Error.Message)
			}
			if paths := srv.RequestedPaths(); len(paths) != 0 {
				t.Errorf("%v %q: requested %q, want none", c.args, id, paths)
			}
		}
	}
}

// A UUID is sent on its record's route.
func TestAUUIDIsSentOnItsRecordsRoute(t *testing.T) {
	const id = "7f8c2b1e-0000-4000-8000-0000000000ff"
	for _, c := range idCommands {
		srv := fakeDigisac(t)
		failure(t, envCredentials(srv), append(c.args, id)...)
		if want := []string{c.collection + id}; !slices.Equal(srv.RequestedPaths(), want) {
			t.Errorf("%v: requested %q, want %q", c.args, srv.RequestedPaths(), want)
		}
	}
}

// --contact and --ticket go to the API as given, whatever their form.
func TestAScopeThatIsNotAUUIDIsSentAsGiven(t *testing.T) {
	for _, noun := range []string{"comments", "events", "messages", "timeline"} {
		for flag, key := range map[string]string{"--contact": "where[contactId]", "--ticket": "where[ticketId]"} {
			for _, id := range []string{"c1", "a/b?x#y"} {
				srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: {"1": `{"data":[],"lastPage":1}`}})
				args := append([]string{noun, "list", flag, id}, commentsWindow...)
				if _, _, err := run(t, envCredentials(srv), "", args...); err != nil {
					t.Fatalf("%v: %v", args, err)
				}
				queries := srv.RequestedQueries(messagesPath)
				if len(queries) != 1 || queries[0].Get(key) != id {
					t.Errorf("%v: queries = %v, want one with %s = %q", args, queries, key, id)
				}
			}
		}
	}
}
