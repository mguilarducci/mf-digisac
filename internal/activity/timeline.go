package activity

import (
	"context"
	"fmt"
	"slices"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/enum"
	"github.com/mguilarducci/mf-digisac/internal/paging"
)

// Kind is which noun an item of a Timeline is.
type Kind string

// The kinds of Activity.
const (
	KindMessage Kind = "message"
	KindComment Kind = "comment"
	KindEvent   Kind = "event"
)

// ValidKinds lists every Kind.
func ValidKinds() []Kind { return []Kind{KindMessage, KindComment, KindEvent} }

// IsValid reports whether k is a known Kind.
func (k Kind) IsValid() bool { return slices.Contains(ValidKinds(), k) }

// TimelineItem is one Activity of a Timeline: its Kind and the model of
// that kind. Exactly one of Message, Comment, Event and Activity is set:
// Activity, the base alone, only for a record whose kind can't be told,
// whose Kind is then unknown{<raw type>}.
type TimelineItem struct {
	Kind     Kind
	Message  *Message
	Comment  *Comment
	Event    *Event
	Activity *Base
}

func (s *service) Timeline(ctx context.Context, q ListQuery) (paging.Page[TimelineItem], error) {
	page, err := listPage(ctx, s, q, listTimeline, digisac.RecordAll, s.timelineItemFromWire)
	if err != nil {
		return paging.Page[TimelineItem]{}, fmt.Errorf("list timeline: %w", err)
	}
	return page, nil
}

// timelineItemFromWire classifies the record once, with the same rule as
// the typed nouns, and converts it with the conversion of its kind. Every
// record is an Event, a Comment or a Message today: a type the CLI does not
// know, no type, or a type of the wrong JSON type is a Message. The last
// branch is defensive, for a record that matches no kind should that rule
// ever narrow: it keeps the record's base, with the Message's author rule,
// under unknown{<raw type>} (ADR 0004 amendment), rather than drop it or
// fail the page.
func (s *service) timelineItemFromWire(w digisac.Message) (TimelineItem, error) {
	switch {
	case isEvent(w):
		e, err := s.eventFromWire(w)
		return TimelineItem{Kind: KindEvent, Event: &e}, err
	case isComment(w):
		c, err := s.commentFromWire(w)
		return TimelineItem{Kind: KindComment, Comment: &c}, err
	case isMessage(w):
		m, err := s.messageFromWire(w)
		return TimelineItem{Kind: KindMessage, Message: &m}, err
	default:
		raw := w.Type.Value()
		if text, ok := w.Type.MalformedText(); ok {
			raw = text
		}
		b, err := baseFromWire(w, messageAuthor(w))
		// No table: no raw type is a Kind, so FromWire always gives
		// unknown{<raw>}, its one rule for that.
		return TimelineItem{Kind: enum.FromWire[Kind](raw, nil), Activity: &b}, err
	}
}
