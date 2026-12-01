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
