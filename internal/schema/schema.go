// Package schema holds what every resource's CLI-owned schema is made of:
// the field list the Concise view, the Detailed view and --fields walk. It
// imports no package of ours, so every domain package and the cli share it.
package schema

// Field is one field of a resource's schema T: its JSON name, whether the
// Concise view holds it, and how to read it from the model. The Detailed
// view holds every field.
type Field[T any] struct {
	Name    string
	Concise bool
	Value   func(T) any
}

// Concise is a field of the Concise view, and so of the Detailed view too.
func Concise[T any](name string, value func(T) any) Field[T] {
	return Field[T]{Name: name, Concise: true, Value: value}
}

// Detailed is a field of the Detailed view only.
func Detailed[T any](name string, value func(T) any) Field[T] {
	return Field[T]{Name: name, Value: value}
}

// Ref is a reference to another resource: its id, and its name when the
// same API call returns it (else null).
type Ref struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

// TicketRef is a reference to a Ticket, labelled by its protocol.
type TicketRef struct {
	ID       string  `json:"id"`
	Protocol *string `json:"protocol"`
}

// MessageRef is a reference to a Message, labelled by its id alone.
type MessageRef struct {
	ID string `json:"id"`
}

// RefTo is a reference to the resource id whose name the call does not
// return, or nil when ok is false: the record has no such resource. It
// reads an optional id as RefTo(opt.Get()).
func RefTo(id string, ok bool) *Ref {
	if !ok {
		return nil
	}
	return &Ref{ID: id}
}

// MessageRefTo is a reference to the Message id, or nil when ok is false.
func MessageRefTo(id string, ok bool) *MessageRef {
	if !ok {
		return nil
	}
	return &MessageRef{ID: id}
}
