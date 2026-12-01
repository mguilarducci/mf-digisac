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
	page, err := listPage(ctx, s, q, digisac.RecordAll, timelineItemFromWire)
	if err != nil {
		return paging.Page[TimelineItem]{}, fmt.Errorf("list timeline: %w", err)
	}
	return page, nil
}

// timelineItemFromWire classifies the record once, as the typed nouns do,
// and converts it with the conversion of its kind. A record of no kind
// keeps its base, with the Message's author rule, under
// unknown{<raw type>}.
func timelineItemFromWire(w digisac.Message) (TimelineItem, error) {
	switch {
	case isEvent(w):
		e, err := eventFromWire(w)
		return TimelineItem{Kind: KindEvent, Event: &e}, err
	case isComment(w):
		c, err := commentFromWire(w)
		return TimelineItem{Kind: KindComment, Comment: &c}, err
	case isMessage(w):
		m, err := messageFromWire(w)
		return TimelineItem{Kind: KindMessage, Message: &m}, err
	default:
		b, err := baseFromWire(w, messageAuthor(w))
		return TimelineItem{Kind: enum.FromWire[Kind](w.Type.Value(), nil), Activity: &b}, err
	}
}
