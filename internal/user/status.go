package user

// Status is what auth status prints: CLI-owned fields only, never the API's
// object for the current User. The command fills it from the credentials
// and Me, so this package never reads credentials itself.
type Status struct {
	URL   string
	User  User
	Token string
}

// StatusField is one field of a schema T, here the Status's: its JSON
// name, whether the Concise view holds it, and how to read it from the
// model. It has the shape of every domain's field type, so the renderer
// reads them all alike.
type StatusField[T any] struct {
	Name    string
	Concise bool
	Value   func(T) any
}

// StatusFields is the Status schema in print order. Status has no views, so
// every field is in the Concise view.
func StatusFields() []StatusField[Status] {
	return []StatusField[Status]{
		{"url", true, func(s Status) any { return s.URL }},
		{"user", true, func(s Status) any { return s.User }},
		{"token", true, func(s Status) any { return s.Token }},
	}
}
