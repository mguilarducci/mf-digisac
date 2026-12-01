package activity

import (
	"context"
	"fmt"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
)

// ListParams is what a list of Activities asks for.
type ListParams struct {
	// Limit is the requested page size, coerced by paging.Limit.
	Limit int
	// PageToken resumes a list at the page it names; "" starts it.
	PageToken string
	// Exactly one of Contact and Ticket scopes the list.
	Contact string
	Ticket  string
	// Since and Until are the Time window bounds as given, read by
	// paging.Window; "" is its default.
	Since string
	Until string
}

// query is a list call checked and resolved to the page it fetches: what
// every noun's query holds.
type query struct {
	params ListParams
	tok    paging.Token
}

// CommentQuery is a ListComments call checked and resolved to the page it
// fetches. Only ListParams.ResolveComments makes one.
type CommentQuery struct{ query }

// EventQuery is a ListEvents call checked and resolved to the page it
// fetches. Only ListParams.ResolveEvents makes one.
type EventQuery struct{ query }

// TimelineQuery is a Timeline call checked and resolved to the page it
// fetches. Only ListParams.ResolveTimeline makes one.
type TimelineQuery struct{ query }

// The nouns a list lists, as its page token holds them, so one noun never
// resumes another's pages.
const (
	listComments = "comments"
	listEvents   = "events"
	listMessages = "messages"
	listTimeline = "timeline"
)

// ResolveComments checks p and resolves it to the page of ListComments it
// asks for, without calling the API, so a command can report a usage error
// before it reads the credentials. The Time window is resolved at the
// instant now on the first page; on a later one the flags are only read and
// matched as typed, and the window is the token's, frozen when the first
// page resolved it. The caller sets exactly one of Contact and Ticket, as
// the cli's checkScope does: Resolve checks only what the caller can't know.
// A scope id that is not a UUID is digisac.ErrInvalidID, a window paging.Window cannot read paging.ErrInvalidWindow, a negative limit
// paging.ErrInvalidLimit, and a page token the CLI did not make, or made
// for another noun, limit, scope or window, paging.ErrInvalidToken or
// paging.ErrTokenMismatch.
func (p ListParams) ResolveComments(now time.Time) (CommentQuery, error) {
	q, err := p.resolve(now, listComments, p.filters())
	return CommentQuery{q}, err
}

// ResolveEvents is ResolveComments for ListEvents.
func (p ListParams) ResolveEvents(now time.Time) (EventQuery, error) {
	q, err := p.resolve(now, listEvents, p.filters())
	return EventQuery{q}, err
}

// ResolveTimeline is ResolveComments for Timeline.
func (p ListParams) ResolveTimeline(now time.Time) (TimelineQuery, error) {
	q, err := p.resolve(now, listTimeline, p.filters())
	return TimelineQuery{q}, err
}

// resolve resolves p for the noun list, which the page token's filters
// hold beside the others given, so one noun never resumes another's pages.
func (p ListParams) resolve(now time.Time, list string, filters map[string]string) (query, error) {
	if p.Contact != "" {
		if err := digisac.CheckID(p.Contact); err != nil {
			return query{}, fmt.Errorf("resolve list: contact %w", err)
		}
	}
	if p.Ticket != "" {
		if err := digisac.CheckID(p.Ticket); err != nil {
			return query{}, fmt.Errorf("resolve list: ticket %w", err)
		}
	}
	filters["list"] = list
	q := paging.Query{Filters: filters}
	if p.PageToken == "" {
		since, until, err := paging.Window(p.Since, p.Until, now)
		if err != nil {
			return query{}, fmt.Errorf("resolve list: %w", err)
		}
		q.Since, q.Until = &since, &until
	} else if err := paging.CheckWindowFlags(p.Since, p.Until); err != nil {
		return query{}, fmt.Errorf("resolve list: %w", err)
	}
	limit, err := paging.Limit(p.Limit)
	if err != nil {
		return query{}, fmt.Errorf("resolve list: %w", err)
	}
	q.PerPage = limit
	tok, err := paging.Resume(p.PageToken, q)
	if err != nil {
		return query{}, fmt.Errorf("resolve list: %w", err)
	}
	// A later page's window is the token's: it must run forward, as the
	// first page's flags must.
	if tok.Since == nil || tok.Until == nil || !tok.Since.Before(*tok.Until) {
		return query{}, fmt.Errorf("resolve list: %w", &paging.InputError{
			Input: paging.InputPageToken, Err: paging.ErrInvalidToken, Reason: "it has no time window that runs forward",
		})
	}
	return query{params: p, tok: tok}, nil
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

func (s *service) ListComments(ctx context.Context, q CommentQuery) (paging.Page[Comment], error) {
	page, err := listPage(ctx, s, q.query, commentRecords, s.commentFromWire)
	if err != nil {
		return paging.Page[Comment]{}, fmt.Errorf("list comments: %w", err)
	}
	return page, nil
}

func (s *service) ListEvents(ctx context.Context, q EventQuery) (paging.Page[Event], error) {
	page, err := listPage(ctx, s, q.query, eventRecords, s.eventFromWire)
	if err != nil {
		return paging.Page[Event]{}, fmt.Errorf("list events: %w", err)
	}
	return page, nil
}

// listPage fetches the page q resolved to, of the records where keeps, and
// converts each with fromWire, in the API's order.
func listPage[T any](ctx context.Context, s *service, q query, where digisac.Where, fromWire func(digisac.Message) (T, error)) (paging.Page[T], error) {
	w, err := s.list(ctx, q, where)
	if err != nil {
		return paging.Page[T]{}, err
	}
	last, hasLast := w.LastPage.Get()
	return paging.PageOf(q.tok, w.Data, last, hasLast, fromWire)
}

// list fetches the page q resolved to, of the records where keeps.
func (s *service) list(ctx context.Context, q query, where digisac.Where) (digisac.Page[digisac.Message], error) {
	tok := q.tok
	w, err := s.src.ListMessages(ctx, digisac.ListMessagesParams{
		PageParams: digisac.PageParams{Page: tok.Page, PerPage: tok.PerPage},
		ContactID:  q.params.Contact,
		TicketID:   q.params.Ticket,
		Since:      *tok.Since,
		Until:      *tok.Until,
		Where:      where,
	})
	if err != nil {
		return digisac.Page[digisac.Message]{}, fmt.Errorf("read records: %w", err)
	}
	return w, nil
}
