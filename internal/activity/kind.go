package activity

import (
	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// The record types the classification reads. A record of an Event type is
// an Event, never a Comment, whatever its isComment mark; a Comment may
// also come as another type with isComment true.
const (
	typeComment   = "comment"
	typeTicket    = "ticket"
	typeSummary   = "summary"
	typeBotAction = "bot_action"
)

// eventRecordTypes are the record types that are Events.
var eventRecordTypes = []string{typeTicket, typeSummary, typeBotAction}

// The classification of a record, declared once per noun as the API's
// where: each list sends its Where so pages stay full, and a record read
// alone is of the noun whose Where keeps it, so get and list never
// disagree. As in SQL, a NULL type or isComment is kept by no
// comparison (an absent flag is false), so such a record is of no noun.
var (
	// eventRecords are the Events: a record of an Event type.
	eventRecords = digisac.Where{All: []digisac.Cond{digisac.In(digisac.ColumnType, eventRecordTypes...)}}
	// commentRecords are the Comments: marked isComment or of type comment,
	// and of no Event type.
	commentRecords = digisac.Where{
		Any: []digisac.Cond{digisac.Eq(digisac.ColumnIsComment, "true"), digisac.Eq(digisac.ColumnType, typeComment)},
		All: []digisac.Cond{digisac.NotIn(digisac.ColumnType, eventRecordTypes...)},
	}
)
