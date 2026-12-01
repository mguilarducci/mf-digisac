package activity

import (
	"slices"

	"github.com/mguilarducci/mf-digisac/internal/schema"
)

// CommentFields is the Comment schema in print order: the Activity base. The
// renderer walks it for the Concise view, the Detailed view and a pick of fields; a
// test fails when a model field is missing from it.
func CommentFields() []schema.Field[Comment] {
	return baseFields(func(c Comment) Base { return c.Base }, nil)
}

// EventFields is the Event schema in print order: the Concise base, the
// Event's type and assignment, then what every Detailed view adds.
func EventFields() []schema.Field[Event] {
	return baseFields(func(e Event) Base { return e.Base }, []schema.Field[Event]{
		schema.Concise("type", func(e Event) any { return e.Type }),
		schema.Concise("assignment", func(e Event) any { return e.Assignment }),
	})
}

// baseFields is the Activity base as fields of T, whose Base base returns:
// the Concise base, then own, the Concise fields of T's kind, then what every
// Detailed view adds, ending with deleted_at.
func baseFields[T any](base func(T) Base, own []schema.Field[T]) []schema.Field[T] {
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
		schema.Detailed("deleted_at", func(v T) any { return base(v).DeletedAt }),
	}
	return slices.Concat(concise, own, detailed)
}
