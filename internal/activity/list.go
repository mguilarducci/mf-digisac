package activity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
)

// ErrInvalidScope is a list scoped by both a Contact and a Ticket, or by
// neither, a usage error like paging's.
var ErrInvalidScope = errors.New("exactly one of --contact or --ticket is required")

// ListParams is what a list of Activities asks for.
type ListParams struct {
	// Limit is the requested page size, coerced by paging.Limit.
	Limit int
	// PageToken resumes a list at the page it names; "" starts it.
	PageToken string
	// Exactly one of Contact and Ticket scopes the list.
	Contact string
	Ticket  string
	// Since and Until are --since and --until as given, read by
	// paging.Window; "" is its default.
	Since string
	Until string
}

// ListQuery is a list call checked and resolved to the page it fetches.
// Only ListParams.Resolve makes one.
type ListQuery struct {
	params ListParams
	// author is the --author of messages list, "" for every author and
	// for the other lists.
	author AuthorFilter
	tok    paging.Token
}

// Resolve checks p and resolves it to the page it asks for, without calling
// the API, so a command can report a usage error before it reads the
// credentials. The Time window is resolved at the instant now on the first
// page; on a later one the flags are only read and matched as typed, and
// the window is the token's, frozen when the first page resolved it. Both scopes or neither is ErrInvalidScope, a
// window paging.Window cannot read paging.ErrInvalidWindow, a negative limit
// paging.ErrInvalidLimit, and a page token the CLI did not make, or made
// for another limit, scope or window, paging.ErrInvalidToken or
// paging.ErrTokenMismatch.
func (p ListParams) Resolve(now time.Time) (ListQuery, error) {
	return p.resolve(now, p.filters())
}

// resolve is Resolve with the page token's filters given.
func (p ListParams) resolve(now time.Time, filters map[string]string) (ListQuery, error) {
	if (p.Contact == "") == (p.Ticket == "") {
		return ListQuery{}, fmt.Errorf("resolve list: %w", ErrInvalidScope)
	}
	q := paging.Query{Filters: filters}
	if p.PageToken == "" {
		since, until, err := paging.Window(p.Since, p.Until, now)
		if err != nil {
			return ListQuery{}, fmt.Errorf("resolve list: %w", err)
		}
		q.Since, q.Until = &since, &until
	} else if err := paging.CheckWindowFlags(p.Since, p.Until); err != nil {
		return ListQuery{}, fmt.Errorf("resolve list: %w", err)
	}
	limit, err := paging.Limit(p.Limit)
	if err != nil {
		return ListQuery{}, fmt.Errorf("resolve list: %w", err)
	}
	q.PerPage = limit
	tok, err := paging.Resume(p.PageToken, q)
	if err != nil {
		return ListQuery{}, fmt.Errorf("resolve list: %w", err)
	}
	if tok.Since == nil || tok.Until == nil {
		return ListQuery{}, fmt.Errorf("resolve list: %w: it has no time window", paging.ErrInvalidToken)
	}
	return ListQuery{params: p, tok: tok}, nil
}

// filters is p's scope and window flags in canonical form, as the page
// token holds them. The window is kept as given, so the same call repeated
// later matches the token, while its resolved dates stay frozen in it.
func (p ListParams) filters() map[string]string {
	f := map[string]string{"since": p.Since, "until": p.Until}
	if f["since"] == "" {
		f["since"] = paging.DefaultSince
	}
	if p.Contact != "" {
		f["contact"] = p.Contact
	}
	if p.Ticket != "" {
		f["ticket"] = p.Ticket
	}
	return f
}

func (s *service) ListComments(ctx context.Context, q ListQuery) (paging.Page[Comment], error) {
	page, err := listPage(ctx, s, q, digisac.RecordComments, commentFromWire)
	if err != nil {
		return paging.Page[Comment]{}, fmt.Errorf("list comments: %w", err)
	}
	return page, nil
}

func (s *service) ListEvents(ctx context.Context, q ListQuery) (paging.Page[Event], error) {
	page, err := listPage(ctx, s, q, digisac.RecordEvents, eventFromWire)
	if err != nil {
		return paging.Page[Event]{}, fmt.Errorf("list events: %w", err)
	}
	return page, nil
}

// listPage fetches the page q resolved to, of the records of kind, and
// converts each with fromWire, in the API's order.
func listPage[T any](ctx context.Context, s *service, q ListQuery, kind digisac.RecordKind, fromWire func(digisac.Message) (T, error)) (paging.Page[T], error) {
	w, err := s.list(ctx, q, kind)
	if err != nil {
		return paging.Page[T]{}, err
	}
	page := paging.Page[T]{Items: make([]T, 0, len(w.Data)), Since: q.tok.Since, Until: q.tok.Until}
	for _, r := range w.Data {
		v, err := fromWire(r)
		if err != nil {
			return paging.Page[T]{}, err
		}
		page.Items = append(page.Items, v)
	}
	if last, hasLast := w.LastPage.Get(); q.tok.HasNext(len(w.Data), last, hasLast) {
		page.Next = q.tok.Next().String()
	}
	return page, nil
}

// list fetches the page q resolved to, of the records of kind.
func (s *service) list(ctx context.Context, q ListQuery, kind digisac.RecordKind) (digisac.Page[digisac.Message], error) {
	tok := q.tok
	if tok.Page < 1 {
		return digisac.Page[digisac.Message]{}, errors.New("the query was not resolved with ListParams.Resolve")
	}
	w, err := s.src.ListMessages(ctx, digisac.ListMessagesParams{
		PageParams: digisac.PageParams{Page: tok.Page, PerPage: tok.PerPage},
		ContactID:  q.params.Contact,
		TicketID:   q.params.Ticket,
		Since:      *tok.Since,
		Until:      *tok.Until,
		Kind:       kind,
		Author:     recordAuthors[q.author],
	})
	if err != nil {
		return digisac.Page[digisac.Message]{}, fmt.Errorf("read records: %w", err)
	}
	return w, nil
}
