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
	base := func(c Comment) Base { return c.Base }
	return append(baseConcise(base), baseDetailed(base)...)
}

// MessageFields is the Message schema of messages list in print order: the
// Concise base, the Message's Concise fields, then the Detailed ones.
func MessageFields() []Field[Message] {
	return messageFields(nil)
}

// MessageGetFields is the Message schema of messages get: MessageFields
// with reactions at the end of the Concise view.
func MessageGetFields() []Field[Message] {
	return messageFields([]Field[Message]{{"reactions", true, func(m Message) any { return m.Reactions }}})
}

func messageFields(extra []Field[Message]) []Field[Message] {
	base := func(m Message) Base { return m.Base }
	fs := baseConcise(base)
	fs = append(fs,
		Field[Message]{"type", true, func(m Message) any { return m.Type }},
		Field[Message]{"file", true, func(m Message) any { return m.File }},
		Field[Message]{"quoted_message", true, func(m Message) any { return m.QuotedMessage }},
		Field[Message]{"reaction_parent_message", true, func(m Message) any { return m.ReactionParentMessage }},
		Field[Message]{"ack", true, func(m Message) any { return m.Ack }},
		Field[Message]{"edited", true, func(m Message) any { return m.Edited }},
		Field[Message]{"revoked", true, func(m Message) any { return m.Revoked }},
		Field[Message]{"has_reaction", true, func(m Message) any { return m.HasReaction }},
		Field[Message]{"location", true, func(m Message) any { return m.Location }},
		Field[Message]{"vcards", true, func(m Message) any { return m.VCards }},
		Field[Message]{"mentions", true, func(m Message) any { return m.Mentions }},
	)
	fs = append(fs, extra...)
	fs = append(fs, baseDetailed(base)...)
	return append(fs,
		Field[Message]{"obfuscated", false, func(m Message) any { return m.Obfuscated }},
		Field[Message]{"origin", false, func(m Message) any { return m.Origin }},
		Field[Message]{"deleted_at", false, func(m Message) any { return m.DeletedAt }},
	)
}

// baseConcise is the Concise Activity base as fields of T, whose Base base
// returns.
func baseConcise[T any](base func(T) Base) []Field[T] {
	return []Field[T]{
		{"id", true, func(v T) any { return base(v).ID }},
		{"timestamp", true, func(v T) any { return base(v).Timestamp }},
		{"contact", true, func(v T) any { return base(v).Contact }},
		{"ticket", true, func(v T) any { return base(v).Ticket }},
		{"author", true, func(v T) any { return base(v).Author }},
		{"text", true, func(v T) any { return base(v).Text }},
	}
}

// baseDetailed is what every Activity's Detailed view adds to the base.
func baseDetailed[T any](base func(T) Base) []Field[T] {
	return []Field[T]{
		{"created_at", false, func(v T) any { return base(v).CreatedAt }},
		{"updated_at", false, func(v T) any { return base(v).UpdatedAt }},
		{"service", false, func(v T) any { return base(v).Service }},
		{"ticket_user", false, func(v T) any { return base(v).TicketUser }},
		{"ticket_department", false, func(v T) any { return base(v).TicketDepartment }},
	}
}
