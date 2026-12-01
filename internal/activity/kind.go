package activity

import (
	"slices"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// The record types the kind reads. A record of an Event type is an Event,
// never a Comment, whatever its isComment mark; a Comment may also come as
// another type with isComment true.
const (
	typeComment   = "comment"
	typeTicket    = "ticket"
	typeSummary   = "summary"
	typeBotAction = "bot_action"
)

// eventRecordTypes are the record types that are Events.
var eventRecordTypes = []string{typeTicket, typeSummary, typeBotAction}

// kindOf is the one Kind of a record already in hand: an Event when its
// type is an Event type; otherwise a Comment when it is marked isComment or
// of type comment; otherwise a Message. A type that is absent, null or of
// the wrong JSON type is no Event type, and an isComment that is absent or
// null is false, so every record has exactly one kind. Every get, the
// download and the Timeline classify by it; each list sends the where
// below it instead.
func kindOf(w digisac.Message) Kind {
	t := w.Type.Value()
	switch {
	case slices.Contains(eventRecordTypes, t):
		return KindEvent
	case w.IsComment.Value() || t == typeComment:
		return KindComment
	default:
		return KindMessage
	}
}

// Each noun's where, which its list sends to the API so pages stay full.
// They state kindOf's rule again, as the API's SQL reads it, and disagree
// with it only on a null column, which no SQL comparison keeps: a record
// with a null type is missing from the Comment and Message lists (NOT IN),
// and one with a null isComment is missing from the Message list
// (isComment = false), though a get and the Timeline see both (spec #153).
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
