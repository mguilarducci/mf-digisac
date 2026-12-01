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

// TimelineItem is one Activity of a Timeline: a Message, a Comment, an
// Event, or an UnknownActivity, a record whose kind can't be told. The
// item is its model, so a kind never lacks the model it names.
//
//sumtype:decl
type TimelineItem interface {
	// Kind is the item's noun, or unknown{<raw type>} for an
	// UnknownActivity.
	Kind() Kind
	timelineItem()
}

// Kind is KindMessage.
func (Message) Kind() Kind { return KindMessage }

// Kind is KindComment.
func (Comment) Kind() Kind { return KindComment }

// Kind is KindEvent.
func (Event) Kind() Kind { return KindEvent }

func (Message) timelineItem()         {}
func (Comment) timelineItem()         {}
func (Event) timelineItem()           {}
func (UnknownActivity) timelineItem() {}

// UnknownActivity is a Timeline item whose kind can't be told: the base of
// its record, with the record's raw type ("" for none, or one of the wrong
// JSON type).
type UnknownActivity struct {
	Base

	RawType string
}

// Kind is unknown{<raw type>}: no raw type is a Kind, so enum.FromWire,
// with no table, gives its one rule for that.
func (u UnknownActivity) Kind() Kind { return enum.FromWire[Kind](u.RawType, nil) }

func (s *service) Timeline(ctx context.Context, q TimelineQuery) (paging.Page[TimelineItem], error) {
	page, err := listPage(ctx, s, q.query, digisac.Where{}, s.timelineItemFromWire)
	if err != nil {
		return paging.Page[TimelineItem]{}, fmt.Errorf("list timeline: %w", err)
	}
	return page, nil
}

// timelineItemFromWire classifies the record once, with the same rules as
// the typed nouns and their lists' where, and converts it with the
// conversion of its kind. A record no list keeps, one with a NULL where a
// where reads (such as an isComment that is null, or no type), is of no
// kind: it keeps the record's base, with the Message's author rule, under
// unknown{<raw type>}, or unknown{} with no type or one of the wrong JSON
// type (ADR 0004 amendment), rather than drop it or fail the page.
func (s *service) timelineItemFromWire(w digisac.Message) (TimelineItem, error) {
	switch {
	case eventRecords.Keeps(w):
		return s.eventFromWire(w)
	case commentRecords.Keeps(w):
		return s.commentFromWire(w)
	case messageRecords.Keeps(w):
		return s.messageFromWire(w)
	default:
		b, err := baseFromWire(w, messageAuthor(w))
		return UnknownActivity{Base: b, RawType: w.Type.Value()}, err
	}
}
