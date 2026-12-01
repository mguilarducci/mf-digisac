package activity

import (
	"context"
	"fmt"
	"slices"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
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

// TimelineItem is one Activity of a Timeline: a Message, a Comment or an
// Event. The item is its model, so a kind never lacks the model it names.
//
//sumtype:decl
type TimelineItem interface {
	// Kind is the item's noun.
	Kind() Kind
	timelineItem()
}

// Kind is KindMessage.
func (Message) Kind() Kind { return KindMessage }

// Kind is KindComment.
func (Comment) Kind() Kind { return KindComment }

// Kind is KindEvent.
func (Event) Kind() Kind { return KindEvent }

func (Message) timelineItem() {}
func (Comment) timelineItem() {}
func (Event) timelineItem()   {}

func (s *service) Timeline(ctx context.Context, q TimelineQuery) (paging.Page[TimelineItem], error) {
	page, err := listPage(ctx, s, q.query, digisac.Where{}, s.timelineItemFromWire)
	if err != nil {
		return paging.Page[TimelineItem]{}, fmt.Errorf("list timeline: %w", err)
	}
	return page, nil
}

// timelineItemFromWire converts the record with the conversion of its one
// kind, kindOf, as every get reads it.
func (s *service) timelineItemFromWire(w digisac.Message) (TimelineItem, error) {
	switch kindOf(w) {
	case KindEvent:
		return s.eventFromWire(w)
	case KindComment:
		return s.commentFromWire(w)
	case KindMessage:
		return s.messageFromWire(w)
	}
	panic(fmt.Sprintf("timeline item: %q is no Kind", kindOf(w))) // unreachable: kindOf returns one of the three
}
