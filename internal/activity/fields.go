package activity

// Field is one field of an Activity schema T: its JSON name, whether the
// Concise view holds it, and how to read it from the model. The Detailed
// view holds every field.
type Field[T any] struct {
	Name    string
	Concise bool
	Value   func(T) any
}

// CommentFields is the Comment schema in print order: the Activity base. The
// renderer walks it for the Concise view, the Detailed view and --fields; a
// test fails when a model field is missing from it.
func CommentFields() []Field[Comment] {
	return baseFields(func(c Comment) Base { return c.Base })
}

// baseFields is the Activity base as fields of T, whose Base base returns:
// the Concise base, then what every Detailed view adds.
func baseFields[T any](base func(T) Base) []Field[T] {
	return []Field[T]{
		{"id", true, func(v T) any { return base(v).ID }},
		{"timestamp", true, func(v T) any { return base(v).Timestamp }},
		{"contact", true, func(v T) any { return base(v).Contact }},
		{"ticket", true, func(v T) any { return base(v).Ticket }},
		{"author", true, func(v T) any { return base(v).Author }},
		{"text", true, func(v T) any { return base(v).Text }},
		{"created_at", false, func(v T) any { return base(v).CreatedAt }},
		{"updated_at", false, func(v T) any { return base(v).UpdatedAt }},
		{"service", false, func(v T) any { return base(v).Service }},
		{"ticket_user", false, func(v T) any { return base(v).TicketUser }},
		{"ticket_department", false, func(v T) any { return base(v).TicketDepartment }},
	}
}
