package activity

import (
	"slices"

	"github.com/mguilarducci/mf-digisac/internal/schema"
)

// CommentFields is the Comment schema in print order: the Activity base. The
// renderer walks it for the Concise view, the Detailed view and a pick of fields; a
// test fails when a model field is missing from it.
func CommentFields() []schema.Field[Comment] {
	return baseFields(func(c Comment) Base { return c.Base }, nil, nil)
}

// BaseFields is the Activity base in print order: what the Timeline prints
// for an Activity whose kind can't be told.
func BaseFields() []schema.Field[Base] {
	return baseFields(func(b Base) Base { return b }, nil, nil)
}

// EventFields is the Event schema in print order: the Concise base, the
// Event's type and assignment, then what every Detailed view adds.
func EventFields() []schema.Field[Event] {
	return baseFields(func(e Event) Base { return e.Base }, []schema.Field[Event]{
		schema.Concise("type", func(e Event) any { return e.Type }),
		schema.Concise("assignment", func(e Event) any { return e.Assignment }),
	}, nil)
}

// baseFields is the Activity base as fields of T, whose Base base returns:
// the Concise base, then own, the Concise fields of T's kind, then what every
// Detailed view adds, with ownDetailed, the Detailed fields of T's kind,
// before deleted_at, which ends every Detailed view.
func baseFields[T any](base func(T) Base, own, ownDetailed []schema.Field[T]) []schema.Field[T] {
	concise := []schema.Field[T]{
		schema.Concise("id", func(v T) any { return base(v).ID }),
		schema.Concise("timestamp", func(v T) any { return base(v).Timestamp }),
		schema.Concise("contact", func(v T) any { return base(v).Contact }),
		schema.Concise("ticket", func(v T) any { return base(v).Ticket }),
		schema.Concise("author", func(v T) any { return base(v).Author }),
		schema.Concise("text", func(v T) any { return base(v).Text }),
	}
	detailed := []schema.Field[T]{
		schema.Detailed("created_at", func(v T) any { return base(v).CreatedAt }),
		schema.Detailed("updated_at", func(v T) any { return base(v).UpdatedAt }),
		schema.Detailed("service", func(v T) any { return base(v).Service }),
		schema.Detailed("ticket_user", func(v T) any { return base(v).TicketUser }),
		schema.Detailed("ticket_department", func(v T) any { return base(v).TicketDepartment }),
	}
	deleted := schema.Detailed("deleted_at", func(v T) any { return base(v).DeletedAt })
	return slices.Concat(concise, own, detailed, ownDetailed, []schema.Field[T]{deleted})
}

// MessageFields is the Message schema of messages list in print order: the
// Activity base with the Message's Concise fields, then the Message's own
// Detailed fields after the base's.
func MessageFields() []schema.Field[Message] {
	return messageFields()
}

// MessageGetFields is the Message schema of messages get: MessageFields
// with reactions at the end of the Concise view.
func MessageGetFields() []schema.Field[Message] {
	return messageFields(schema.Concise("reactions", func(m Message) any { return m.Reactions }))
}

// messageFields is the Message schema with extra at the end of its Concise
// view.
func messageFields(extra ...schema.Field[Message]) []schema.Field[Message] {
	concise := []schema.Field[Message]{
		schema.Concise("type", func(m Message) any { return m.Type }),
		schema.Concise("file", func(m Message) any { return m.File }),
		schema.Concise("quoted_message", func(m Message) any { return m.QuotedMessage }),
		schema.Concise("reaction_parent_message", func(m Message) any { return m.ReactionParentMessage }),
		schema.Concise("ack", func(m Message) any { return m.Ack }),
		schema.Concise("edited", func(m Message) any { return m.Edited }),
		schema.Concise("revoked", func(m Message) any { return m.Revoked }),
		schema.Concise("has_reaction", func(m Message) any { return m.HasReaction }),
		schema.Concise("location", func(m Message) any { return m.Location }),
		schema.Concise("vcards", func(m Message) any { return m.VCards }),
		schema.Concise("mentions", func(m Message) any { return m.Mentions }),
	}
	detailed := []schema.Field[Message]{
		schema.Detailed("obfuscated", func(m Message) any { return m.Obfuscated }),
		schema.Detailed("origin", func(m Message) any { return m.Origin }),
	}
	return baseFields(func(m Message) Base { return m.Base }, slices.Concat(concise, extra), detailed)
}
