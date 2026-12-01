package cli

import (
	"slices"
	"testing"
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
