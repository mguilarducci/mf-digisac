package activity

import "slices"

// Field is one field of an Activity schema T: its JSON name, whether the
// Concise view holds it, and how to read it from the model. The Detailed
// view holds every field.
type Field[T any] struct {
	Name    string
	Concise bool
	Value   func(T) any
}

// CommentFields is the Comment schema in print order: the Activity base. The
// renderer walks it for the Concise view, the Detailed view and a pick of fields; a
// test fails when a model field is missing from it.
func CommentFields() []Field[Comment] {
	return baseFields(func(c Comment) Base { return c.Base }, nil, nil)
}

// BaseFields is the Activity base in print order: what the Timeline prints
// for an Activity whose kind can't be told.
func BaseFields() []Field[Base] {
	return baseFields(func(b Base) Base { return b }, nil, nil)
}

// EventFields is the Event schema in print order: the Concise base, the
// Event's type and assignment, then what every Detailed view adds.
func EventFields() []Field[Event] {
	return baseFields(func(e Event) Base { return e.Base }, []Field[Event]{
		{"type", true, func(e Event) any { return e.Type }},
		{"assignment", true, func(e Event) any { return e.Assignment }},
	}, nil)
}

// baseFields is the Activity base as fields of T, whose Base base returns:
// the Concise base, then own, the Concise fields of T's kind, then what every
// Detailed view adds, with ownDetailed, the Detailed fields of T's kind,
// before deleted_at, which ends every Detailed view.
func baseFields[T any](base func(T) Base, own, ownDetailed []Field[T]) []Field[T] {
	concise := []Field[T]{
		{"id", true, func(v T) any { return base(v).ID }},
		{"timestamp", true, func(v T) any { return base(v).Timestamp }},
		{"contact", true, func(v T) any { return base(v).Contact }},
		{"ticket", true, func(v T) any { return base(v).Ticket }},
		{"author", true, func(v T) any { return base(v).Author }},
		{"text", true, func(v T) any { return base(v).Text }},
	}
	detailed := []Field[T]{
		{"created_at", false, func(v T) any { return base(v).CreatedAt }},
		{"updated_at", false, func(v T) any { return base(v).UpdatedAt }},
		{"service", false, func(v T) any { return base(v).Service }},
		{"ticket_user", false, func(v T) any { return base(v).TicketUser }},
		{"ticket_department", false, func(v T) any { return base(v).TicketDepartment }},
	}
	deleted := Field[T]{"deleted_at", false, func(v T) any { return base(v).DeletedAt }}
	return slices.Concat(concise, own, detailed, ownDetailed, []Field[T]{deleted})
}

// MessageFields is the Message schema of messages list in print order: the
// Activity base with the Message's Concise fields, then the Message's own
// Detailed fields after the base's.
func MessageFields() []Field[Message] {
	return messageFields()
}

// MessageGetFields is the Message schema of messages get: MessageFields
// with reactions at the end of the Concise view.
func MessageGetFields() []Field[Message] {
	return messageFields(Field[Message]{"reactions", true, func(m Message) any { return m.Reactions }})
}

// messageFields is the Message schema with extra at the end of its Concise
// view.
func messageFields(extra ...Field[Message]) []Field[Message] {
	concise := []Field[Message]{
		{"type", true, func(m Message) any { return m.Type }},
		{"file", true, func(m Message) any { return m.File }},
		{"quoted_message", true, func(m Message) any { return m.QuotedMessage }},
		{"reaction_parent_message", true, func(m Message) any { return m.ReactionParentMessage }},
		{"ack", true, func(m Message) any { return m.Ack }},
		{"edited", true, func(m Message) any { return m.Edited }},
		{"revoked", true, func(m Message) any { return m.Revoked }},
		{"has_reaction", true, func(m Message) any { return m.HasReaction }},
		{"location", true, func(m Message) any { return m.Location }},
		{"vcards", true, func(m Message) any { return m.VCards }},
		{"mentions", true, func(m Message) any { return m.Mentions }},
	}
	detailed := []Field[Message]{
		{"obfuscated", false, func(m Message) any { return m.Obfuscated }},
		{"origin", false, func(m Message) any { return m.Origin }},
	}
	return baseFields(func(m Message) Base { return m.Base }, slices.Concat(concise, extra), detailed)
}
