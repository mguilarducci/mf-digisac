package user

import "github.com/mguilarducci/mf-digisac/internal/schema"

// Status is what auth status prints: CLI-owned fields only, never the API's
// object for the current User. The command fills it from the credentials
// and Me, so this package never reads credentials itself.
type Status struct {
	URL   string
	User  User
	Token string
}

// StatusFields is the Status schema in print order. Status has no views, so
// every field is in the Concise view.
func StatusFields() []schema.Field[Status] {
	return []schema.Field[Status]{
		schema.Concise("url", func(s Status) any { return s.URL }),
		schema.Concise("user", func(s Status) any { return s.User }),
		schema.Concise("token", func(s Status) any { return s.Token }),
	}
}
