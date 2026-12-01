package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// pagedList is one list command whose first page has a next page, with
// the flags that list it.
type pagedList struct {
	args []string
	page string
}

// activityLists are the Activity lists, scoped and windowed alike, so only
// the noun differs between their tokens.
var activityLists = map[string]pagedList{
	"comments": {[]string{"comments", "list"}, commentsPage1},
	"events":   {[]string{"events", "list"}, eventsPage1},
	"messages": {[]string{"messages", "list"}, messagesPage1},
	"timeline": {[]string{"timeline", "list"}, timelinePage},
}

// activityListFlags are the flags every Activity list above is called with.
var activityListFlags = []string{"--contact", "c1", "--since", "2026-11-01", "--until", "2026-11-22T00:00:00Z"}

// firstPageToken runs l's first page against a fake API and returns its
// next_page_token.
func firstPageToken(t *testing.T, l pagedList, flags []string) string {
	t.Helper()
	srv := testutil.NewFakeDigisac(t, defaultRoutes, testutil.Routes{messagesPath: {"1": l.page}, contactsPath: {"1": l.page}})
	stdout, _, err := run(t, envCredentials(srv), "", append(append([]string{}, l.args...), flags...)...)
	if err != nil {
		t.Fatalf("%v: %v", l.args, err)
	}
	var out struct {
		Next *string `json:"next_page_token"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatal(err)
	}
	if out.Next == nil {
		t.Fatalf("%v printed no next_page_token", l.args)
	}
	return *out.Next
}

// A page token belongs to the noun that made it: given to another noun
// with otherwise the same flags, it is a usage error before the
// credentials are read, while the noun that made it goes on to them.
func TestAPageTokenOfOneActivityNounIsAUsageErrorOnAnother(t *testing.T) {
	for from, made := range activityLists {
		tok := firstPageToken(t, made, activityListFlags)
		for to, l := range activityLists {
			t.Run(from+" token on "+to, func(t *testing.T) {
				args := append(append(append([]string{}, l.args...), activityListFlags...), "--page-token", tok)
				got, exit := failure(t, nil, args...)
				if from == to {
					if got.Error.Code != "not_authenticated" || exit != 4 {
						t.Errorf("code = %q, exit = %d, want not_authenticated, 4 (%s)", got.Error.Code, exit, got.Error.Message)
					}
					return
				}
				if got.Error.Code != "usage_error" || exit != 2 || !strings.Contains(got.Error.Message, "--page-token") {
					t.Errorf("code = %q, exit = %d, message = %q; want usage_error, 2, naming --page-token", got.Error.Code, exit, got.Error.Message)
				}
			})
		}
	}
}

// A contacts token and an Activity token never resume each other.
func TestAPageTokenOfContactsAndOfAnActivityNounNeverMix(t *testing.T) {
	contactsTok := firstPageToken(t, pagedList{[]string{"contacts", "list"}, contactsPage1}, nil)
	commentsTok := firstPageToken(t, activityLists["comments"], activityListFlags)
	for name, args := range map[string][]string{
		"contacts token on comments": append(append([]string{"comments", "list"}, activityListFlags...), "--page-token", contactsTok),
		"comments token on contacts": {"contacts", "list", "--page-token", commentsTok},
	} {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, args...)
			if got.Error.Code != "usage_error" || exit != 2 || !strings.Contains(got.Error.Message, "--page-token") {
				t.Errorf("code = %q, exit = %d, message = %q; want usage_error, 2, naming --page-token", got.Error.Code, exit, got.Error.Message)
			}
		})
	}
}
