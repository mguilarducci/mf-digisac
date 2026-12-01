package activity

import (
	"context"
	"fmt"
	"slices"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/enum"
	"github.com/mguilarducci/mf-digisac/internal/schema"
)

// Event is an Activity Digisac writes itself: a Ticket opened, transferred
// or closed, a ticket summary or a bot step. Assignment is the Ticket's
// move, null on an Event that does not record one.
type Event struct {
	Base

	Type       EventType
	Assignment *Assignment
}

// Assignment is where a Ticket moved: from which User and Department, to
// which.
type Assignment struct {
	From Party `json:"from"`
	To   Party `json:"to"`
}

// Party is one side of an Assignment. A nil reference prints as null.
type Party struct {
	User       *schema.Ref `json:"user"`
	Department *schema.Ref `json:"department"`
}

// EventType is which kind of Event a record is.
type EventType string

// The Event types.
const (
	EventTypeTicketOpen     EventType = "ticket_open"
	EventTypeTicketTransfer EventType = "ticket_transfer"
	EventTypeTicketClose    EventType = "ticket_close"
	EventTypeSummary        EventType = "summary"
	EventTypeBotAction      EventType = "bot_action"
)

// ValidEventTypes lists every EventType.
func ValidEventTypes() []EventType {
	return []EventType{EventTypeTicketOpen, EventTypeTicketTransfer, EventTypeTicketClose, EventTypeSummary, EventTypeBotAction}
}

// IsValid reports whether t is a known EventType.
func (t EventType) IsValid() bool { return slices.Contains(ValidEventTypes(), t) }

// eventTypes maps the raw Event type, eventRawType, to ours.
var eventTypes = map[string]EventType{
	"ticketOpen":          EventTypeTicketOpen,
	"ticketTransfer":      EventTypeTicketTransfer,
	"ticketClose":         EventTypeTicketClose,
	digisac.TypeSummary:   EventTypeSummary,
	digisac.TypeBotAction: EventTypeBotAction,
}

func (s *service) GetEvent(ctx context.Context, id string) (Event, error) {
	w, err := s.get(ctx, id)
	if err != nil {
		return Event{}, fmt.Errorf("get event %s: %w", id, err)
	}
	if !isEvent(w) {
		return Event{}, fmt.Errorf("get event %s: %w: the record is not an event", id, digisac.ErrNotFound)
	}
	return s.eventFromWire(w)
}

// isEvent tells an Event record by its type alone: one of
// digisac.EventTypes, which events list filters on in the API's where. An
// Event type wins over the isComment mark.
func isEvent(w digisac.Message) bool {
	return slices.Contains(digisac.EventTypes(), w.Type.Value())
}

// eventRawType is the record's type, or for a ticket record the one flag
// of data.ticketOpen, ticketTransfer and ticketClose it sets. A ticket
// record that sets none or several stays ticket, which no type maps.
func eventRawType(w digisac.Message) string {
	t := w.Type.Value()
	if t != digisac.TypeTicket {
		return t
	}
	d := w.Data.Value()
	var set []string
	for name, flag := range map[string]digisac.Opt[bool]{
		"ticketOpen": d.TicketOpen, "ticketTransfer": d.TicketTransfer, "ticketClose": d.TicketClose,
	} {
		if flag.Value() {
			set = append(set, name)
		}
	}
	if len(set) != 1 {
		return t
	}
	return set[0]
}

func (s *service) eventFromWire(w digisac.Message) (Event, error) {
	snap, hasSnap := w.Data.Value().TicketTransferSnapshot.Get()
	if w.Type.Value() != digisac.TypeTicket {
		hasSnap = false
	}
	b, err := baseFromWire(w, eventAuthor(w, snap, hasSnap))
	if err != nil {
		return Event{}, err
	}
	e := Event{Base: b, Type: enum.FromWire(eventRawType(w), eventTypes)}
	// A ticket record keeps its transfer comment in the snapshot; without
	// one, its own text stays.
	if c, ok := snap.Comments.Get(); ok && hasSnap {
		e.Text = &c
	}
	if hasSnap {
		e.Assignment = &Assignment{
			From: Party{User: schema.RefTo(snap.FromUserID.Get()), Department: schema.RefTo(snap.FromDepartmentID.Get())},
			To:   Party{User: schema.RefTo(snap.ToUserID.Get()), Department: schema.RefTo(snap.ToDepartmentID.Get())},
		}
	}
	return e, nil
}

// eventAuthor is who an Event is by: the bot for a bot step; on a ticket
// record, the User who acted (the snapshot's byUserId, else the record's
// userId); and Digisac for a summary, the automatic distribution and a
// ticket record with no User at all.
func eventAuthor(w digisac.Message, snap digisac.TicketTransferSnapshot, hasSnap bool) Author {
	switch w.Type.Value() {
	case digisac.TypeBotAction:
		return Author{Kind: AuthorKindBot}
	case digisac.TypeTicket:
	default:
		return Author{Kind: AuthorKindDigisac}
	}
	if hasSnap && snap.FromDistribution.Value() {
		return Author{Kind: AuthorKindDigisac}
	}
	id, ok := snap.ByUserID.Get()
	if !hasSnap || !ok {
		id, ok = w.UserID.Get()
	}
	if !ok {
		return Author{Kind: AuthorKindDigisac}
	}
	a := Author{Kind: AuthorKindUser, ID: &id}
	// The user include brings the record's User; its name is free only when
	// that User is the one who acted.
	if uid, ok := w.UserID.Get(); ok && uid == id {
		a.Name = w.User.Value().Name.Ptr()
	}
	return a
}
