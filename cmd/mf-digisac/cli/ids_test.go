package cli

import (
	"slices"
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

// The CLI does not guess the API's id format: an id that is not a UUID is
// sent, and a record the API doesn't have is not_found.
func TestAnIDThatIsNotAUUIDIsSentToTheAPI(t *testing.T) {
	for _, c := range idCommands {
		srv := fakeDigisac(t)
		got, exit := failure(t, envCredentials(srv), append(c.args, "k1")...)
		if got.Error.Code != "not_found" || exit != 1 {
			t.Errorf("%v k1: code = %q, exit = %d, want not_found, 1 (%s)", c.args, got.Error.Code, exit, got.Error.Message)
		}
		if want := c.collection + "k1"; !slices.Contains(srv.RequestedPaths(), want) {
			t.Errorf("%v k1: requested %q, want %q", c.args, srv.RequestedPaths(), want)
		}
	}
}

// An id is one segment of its collection's route, whatever it holds: no
// character of it can reach another route of the API.
func TestAnIDIsSentEscapedOnItsOwnRoute(t *testing.T) {
	for id, escaped := range map[string]string{
		"a/b":   "a%2Fb",
		"../me": "..%2Fme",
		"..":    "%2E%2E",
		".":     "%2E",
		"k?x=1": "k%3Fx=1",
		"k#x":   "k%23x",
		"k 1%":  "k%201%25",
	} {
		for _, c := range idCommands {
			srv := fakeDigisac(t)
			got, exit := failure(t, envCredentials(srv), append(c.args, id)...)
			if got.Error.Code != "not_found" || exit != 1 {
				t.Errorf("%v %q: code = %q, exit = %d, want not_found, 1 (%s)", c.args, id, got.Error.Code, exit, got.Error.Message)
			}
			if want := []string{c.collection + escaped}; !slices.Equal(srv.RequestedPaths(), want) {
				t.Errorf("%v %q: requested %q, want %q", c.args, id, srv.RequestedPaths(), want)
			}
		}
	}
}

// An empty id is no id: it would name the collection itself, so it is a
// usage error and no request is made.
func TestAnEmptyIDIsAUsageError(t *testing.T) {
	for _, c := range idCommands {
		srv := fakeDigisac(t)
		got, exit := failure(t, envCredentials(srv), append(c.args, "")...)
		if got.Error.Code != "usage_error" || exit != 2 {
			t.Errorf("%v \"\": code = %q, exit = %d, want usage_error, 2 (%s)", c.args, got.Error.Code, exit, got.Error.Message)
		}
		if paths := srv.RequestedPaths(); len(paths) != 0 {
			t.Errorf("%v \"\": requested %q, want none", c.args, paths)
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
