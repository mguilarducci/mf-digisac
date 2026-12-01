package activity

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/paging"
)

// AuthorFilter is the author filter of the Messages list: who wrote the Messages to
// list. It is not AuthorKind, which adds digisac: no Message is written by
// Digisac itself.
type AuthorFilter string

// The author filters.
const (
	AuthorFilterContact AuthorFilter = "contact"
	AuthorFilterUser    AuthorFilter = "user"
	AuthorFilterBot     AuthorFilter = "bot"
)

// ValidAuthorFilters lists every AuthorFilter.
func ValidAuthorFilters() []AuthorFilter {
	return []AuthorFilter{AuthorFilterContact, AuthorFilterUser, AuthorFilterBot}
}

// IsValid reports whether f is a known AuthorFilter.
func (f AuthorFilter) IsValid() bool { return slices.Contains(ValidAuthorFilters(), f) }

// ErrInvalidAuthor is an author filter that is no AuthorFilter, as an
// *AuthorError.
var ErrInvalidAuthor = errors.New("invalid author filter")

// AuthorError is an author filter that is no AuthorFilter: Value is the one
// given. It is ErrInvalidAuthor.
type AuthorError struct {
	Value AuthorFilter
}

func (e *AuthorError) Error() string { return fmt.Sprintf("%s %q", ErrInvalidAuthor, e.Value) }

func (e *AuthorError) Unwrap() error { return ErrInvalidAuthor }

// MessageListParams is what messages list asks for: a list of Activities,
// optionally of one author only ("" is every author).
type MessageListParams struct {
	ListParams

	Author AuthorFilter
}

// MessageQuery is a ListMessages call checked and resolved to the page it
// fetches, with its author filter. Only MessageListParams.Resolve makes
// one.
type MessageQuery struct {
	query

	author AuthorFilter
}

// Resolve is ListParams.ResolveComments for ListMessages, with the author
// kept in the page token. An Author that is no AuthorFilter is
// ErrInvalidAuthor, checked after the scope, as every list checks it first.
func (p MessageListParams) Resolve(now time.Time) (MessageQuery, error) {
	if err := p.checkScope(); err != nil {
		return MessageQuery{}, fmt.Errorf("resolve list: %w", err)
	}
	if p.Author != "" && !p.Author.IsValid() {
		return MessageQuery{}, fmt.Errorf("resolve list: %w", &AuthorError{Value: p.Author})
	}
	filters := p.filters()
	if p.Author != "" {
		filters["author"] = string(p.Author)
	}
	q, err := p.resolve(now, listMessages, filters)
	if err != nil {
		return MessageQuery{}, err
	}
	return MessageQuery{query: q, author: p.Author}, nil
}

func (s *service) ListMessages(ctx context.Context, q MessageQuery) (paging.Page[Message], error) {
	page, err := listPage(ctx, s, q.query, messagesBy(q.author), s.messageFromWire)
	if err != nil {
		return paging.Page[Message]{}, fmt.Errorf("list messages: %w", err)
	}
	return page, nil
}
