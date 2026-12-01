package activity

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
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

// recordAuthors maps each AuthorFilter to the client's.
var recordAuthors = map[AuthorFilter]digisac.RecordAuthor{
	AuthorFilterContact: digisac.AuthorContact,
	AuthorFilterUser:    digisac.AuthorUser,
	AuthorFilterBot:     digisac.AuthorBot,
}

// ErrInvalidAuthor is an Author filter that is not one of
// ValidAuthorFilters, a usage error like paging's.
var ErrInvalidAuthor = errors.New("invalid author filter")

// MessageListParams is what messages list asks for: a list of Activities,
// optionally of one author only ("" is every author).
type MessageListParams struct {
	ListParams

	Author AuthorFilter
}

// Resolve is ListParams.ResolveComments for ListMessages, with the author
// kept in the page token. An Author outside ValidAuthorFilters is
// ErrInvalidAuthor.
func (p MessageListParams) Resolve(now time.Time) (ListQuery, error) {
	if p.Author != "" && !p.Author.IsValid() {
		return ListQuery{}, fmt.Errorf("resolve messages list: %w: %q", ErrInvalidAuthor, p.Author)
	}
	filters := p.filters()
	if p.Author != "" {
		filters["author"] = string(p.Author)
	}
	q, err := p.resolve(now, listMessages, filters)
	if err != nil {
		return ListQuery{}, err
	}
	q.author = p.Author
	return q, nil
}

func (s *service) ListMessages(ctx context.Context, q ListQuery) (paging.Page[Message], error) {
	page, err := listPage(ctx, s, q, listMessages, digisac.RecordMessages, s.messageFromWire)
	if err != nil {
		return paging.Page[Message]{}, fmt.Errorf("list messages: %w", err)
	}
	return page, nil
}
