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

// AuthorFilter is the --author of messages list: who wrote the Messages to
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
var ErrInvalidAuthor = errors.New("invalid --author")

// MessageListParams is what messages list asks for: a list of Activities,
// optionally of one author only ("" is every author).
type MessageListParams struct {
	ListParams

	Author AuthorFilter
}

// Resolve is ListParams.Resolve, with the author kept in the page token. An
// Author outside ValidAuthorFilters is ErrInvalidAuthor.
func (p MessageListParams) Resolve(now time.Time) (ListQuery, error) {
	if p.Author != "" && !p.Author.IsValid() {
		return ListQuery{}, fmt.Errorf("resolve messages list: %w: %q", ErrInvalidAuthor, p.Author)
	}
	filters := p.filters()
	if p.Author != "" {
		filters["author"] = string(p.Author)
	}
	q, err := p.resolve(now, filters)
	if err != nil {
		return ListQuery{}, err
	}
	q.author = p.Author
	return q, nil
}

func (s *service) ListMessages(ctx context.Context, q ListQuery) (paging.Page[Message], error) {
	w, err := s.list(ctx, q, digisac.RecordMessages, recordAuthors[q.author])
	if err != nil {
		return paging.Page[Message]{}, fmt.Errorf("list messages: %w", err)
	}
	page := paging.Page[Message]{Items: make([]Message, 0, len(w.Data)), Since: q.tok.Since, Until: q.tok.Until}
	for _, r := range w.Data {
		m, err := messageFromWire(r)
		if err != nil {
			return paging.Page[Message]{}, fmt.Errorf("list messages: %w", err)
		}
		page.Items = append(page.Items, m)
	}
	if last, hasLast := w.LastPage.Get(); q.tok.HasNext(len(w.Data), last, hasLast) {
		page.Next = q.tok.Next().String()
	}
	return page, nil
}
