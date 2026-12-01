package activity

import (
	"slices"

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
// alone is of the noun whose Where keeps it, so get, list and the Timeline
// never disagree. As in SQL, a NULL type or isComment is kept by no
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
	// messageRecords are the Messages: not marked isComment, and of a type
	// that is neither comment nor an Event's, so a type the CLI does not
	// know is still a Message.
	messageRecords = digisac.Where{All: []digisac.Cond{
		digisac.Eq(digisac.ColumnIsComment, "false"),
		digisac.NotIn(digisac.ColumnType, slices.Concat([]string{typeComment}, eventRecordTypes)...),
	}}
)

// authorRecords are the conditions each AuthorFilter adds to messageRecords:
// what the Contact sent (not from the Account, not from a bot), what a User
// sent (from the Account, not from a bot), and what a bot sent.
var authorRecords = map[AuthorFilter][]digisac.Cond{
	AuthorFilterContact: {digisac.Eq(digisac.ColumnIsFromMe, "false"), digisac.Eq(digisac.ColumnIsFromBot, "false")},
	AuthorFilterUser:    {digisac.Eq(digisac.ColumnIsFromMe, "true"), digisac.Eq(digisac.ColumnIsFromBot, "false")},
	AuthorFilterBot:     {digisac.Eq(digisac.ColumnIsFromBot, "true")},
}

// messagesBy is the Where of the Messages author wrote; "" is every author.
func messagesBy(author AuthorFilter) digisac.Where {
	return digisac.Where{All: slices.Concat(messageRecords.All, authorRecords[author])}
}
