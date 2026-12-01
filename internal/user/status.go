package user

// Status is what auth status prints: CLI-owned fields only, never the API's
// object for the current User. The command fills it from the credentials
// and Me, so this package never reads credentials itself.
type Status struct {
	URL   string
	User  User
	Token string
}

// StatusField is one field of the Status schema: its JSON name, whether the
// Concise view holds it, and how to read it from the model.
type StatusField struct {
	Name    string
	Concise bool
	Value   func(Status) any
}

// StatusFields is the Status schema in print order. Status has no views, so
// every field is in the Concise view.
func StatusFields() []StatusField {
	return []StatusField{
		{"url", true, func(s Status) any { return s.URL }},
		{"user", true, func(s Status) any { return s.User }},
		{"token", true, func(s Status) any { return s.Token }},
	}
}
