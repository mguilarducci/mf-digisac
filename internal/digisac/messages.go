package digisac

import (
	"bytes"
	"context"
	"net/url"
	"strconv"
	"time"
)

// Message is a message record as GET /messages and GET /messages/:id return
// it, with the keys the CLI reads. Digisac stores messages, comments and
// ticket events all as message records. Every key decodes leniently (see
// Opt); the domain checks the required ones.
type Message struct {
	ID                 Opt[string]      `json:"id"`
	Timestamp          Opt[string]      `json:"timestamp"`
	Type               Opt[string]      `json:"type"`
	IsComment          Opt[bool]        `json:"isComment"`
	IsFromMe           Opt[bool]        `json:"isFromMe"`
	IsFromBot          Opt[bool]        `json:"isFromBot"`
	Text               Opt[string]      `json:"text"`
	ContactID          Opt[string]      `json:"contactId"`
	TicketID           Opt[string]      `json:"ticketId"`
	UserID             Opt[string]      `json:"userId"`
	FromID             Opt[string]      `json:"fromId"`
	ServiceID          Opt[string]      `json:"serviceId"`
	TicketUserID       Opt[string]      `json:"ticketUserId"`
	TicketDepartmentID Opt[string]      `json:"ticketDepartmentId"`
	CreatedAt          Opt[string]      `json:"createdAt"`
	UpdatedAt          Opt[string]      `json:"updatedAt"`
	Data               Opt[MessageData] `json:"data"`

	// Relations, present only when the query includes them.
	Contact Opt[IncludedContact] `json:"contact"`
	Ticket  Opt[IncludedTicket]  `json:"ticket"`
	From    Opt[IncludedContact] `json:"from"`
	User    Opt[IncludedUser]    `json:"user"`
}

// MessageData is the free-form data of a record, with the keys the CLI
// reads. Ticket records set exactly one of TicketOpen, TicketTransfer and
// TicketClose, and a TicketTransferSnapshot.
type MessageData struct {
	TicketOpen             Opt[bool]                   `json:"ticketOpen"`
	TicketTransfer         Opt[bool]                   `json:"ticketTransfer"`
	TicketClose            Opt[bool]                   `json:"ticketClose"`
	TicketTransferSnapshot Opt[TicketTransferSnapshot] `json:"ticketTransferSnapshot"`
}

// TicketTransferSnapshot is the copy of a ticket's transfer step a ticket
// record holds: who acted, from and to which user and department, the
// comment, and whether the automatic distribution did it.
type TicketTransferSnapshot struct {
	ByUserID         Opt[string] `json:"byUserId"`
	Comments         Opt[string] `json:"comments"`
	FromDistribution Opt[bool]   `json:"fromDistribution"`
	FromUserID       Opt[string] `json:"fromUserId"`
	FromDepartmentID Opt[string] `json:"fromDepartmentId"`
	ToUserID         Opt[string] `json:"toUserId"`
	ToDepartmentID   Opt[string] `json:"toDepartmentId"`
}

// IncludedContact is the contact of a record, as an include brings it.
type IncludedContact struct {
	ID   Opt[string] `json:"id"`
	Name Opt[string] `json:"name"`
}

// IncludedUser is the user of a record, as an include brings it.
type IncludedUser struct {
	ID   Opt[string] `json:"id"`
	Name Opt[string] `json:"name"`
}

// messageIncludes are the includes of every message-record query. The API
// silently drops others, such as ticketUser and ticketDepartment.
var messageIncludes = []string{"file", "contact", "ticket", "from", "user"}

func setMessageIncludes(q url.Values) {
	for i, inc := range messageIncludes {
		q.Set("include["+strconv.Itoa(i)+"]", inc)
	}
}

// GetMessage returns the message record id with the includes of every
// message-record query (GET /api/v1/messages/:id). An empty or null body is
// found false, and the caller decides what that means.
func (c *Client) GetMessage(ctx context.Context, id string) (Message, bool, error) {
	q := url.Values{}
	setMessageIncludes(q)
	path := "/api/v1/messages/" + url.PathEscape(id) + "?" + q.Encode()
	raw, err := c.fetch(ctx, path)
	if err != nil {
		return Message{}, false, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return Message{}, false, nil
	}
	// A JSON null leaves out nil, as an empty body.
	var out *Message
	if err := decode(path, raw, &out); err != nil || out == nil {
		return Message{}, false, err
	}
	return *out, true, nil
}

// The record types that are events. A record of one of them is an event,
// never a comment, whatever its isComment mark.
const (
	TypeTicket    = "ticket"
	TypeSummary   = "summary"
	TypeBotAction = "bot_action"
)

// EventTypes is the one list of the record types that are events, which
// both list filters and the domain's classification read.
func EventTypes() []string { return []string{TypeTicket, TypeSummary, TypeBotAction} }

// RecordKind selects which message records a list returns, in the API's
// where, so pages stay full.
type RecordKind string

// The record kinds a list can select.
const (
	// RecordComments keeps the comments: isComment true, or type comment,
	// and no type of EventTypes.
	RecordComments RecordKind = "comment"
	// RecordEvents keeps the events: type ticket, summary or bot_action.
	RecordEvents RecordKind = "event"
)

// ListMessagesParams selects one page of the message records of one contact
// or one ticket, in [Since, Until).
type ListMessagesParams struct {
	PageParams

	// Exactly one of ContactID and TicketID scopes the list.
	ContactID string
	TicketID  string
	Since     time.Time
	Until     time.Time
	Kind      RecordKind
}

// ListMessages returns one page of message records with the includes of
// every message-record query, oldest first (GET /api/v1/messages).
func (c *Client) ListMessages(ctx context.Context, p ListMessagesParams) (Page[Message], error) {
	q := url.Values{}
	setMessageIncludes(q)
	q.Set("order[0][0]", "timestamp")
	q.Set("order[0][1]", "ASC")
	if p.ContactID != "" {
		q.Set("where[contactId]", p.ContactID)
	}
	if p.TicketID != "" {
		q.Set("where[ticketId]", p.TicketID)
	}
	q.Set("where[timestamp][$gte]", p.Since.UTC().Format(time.RFC3339Nano))
	q.Set("where[timestamp][$lt]", p.Until.UTC().Format(time.RFC3339Nano))
	switch p.Kind {
	case RecordComments:
		q.Set("where[$or][0][isComment]", "true")
		q.Set("where[$or][1][type]", "comment")
		for i, t := range EventTypes() {
			q.Set("where[type][$notIn]["+strconv.Itoa(i)+"]", t)
		}
	case RecordEvents:
		for i, t := range EventTypes() {
			q.Set("where[type][$in]["+strconv.Itoa(i)+"]", t)
		}
	}
	return getPage[Message](ctx, c, "/api/v1/messages", q, p.PageParams)
}
