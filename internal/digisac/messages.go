package digisac

import (
	"bytes"
	"context"
	"net/url"
	"strconv"
)

// Message is a message record as GET /messages and GET /messages/:id return
// it, with the keys the CLI reads. Digisac stores messages, comments and
// ticket events all as message records. Every key decodes leniently (see
// Opt); the domain checks the required ones.
type Message struct {
	ID                 Opt[string] `json:"id"`
	Timestamp          Opt[string] `json:"timestamp"`
	Type               Opt[string] `json:"type"`
	IsComment          Opt[bool]   `json:"isComment"`
	IsFromMe           Opt[bool]   `json:"isFromMe"`
	IsFromBot          Opt[bool]   `json:"isFromBot"`
	Text               Opt[string] `json:"text"`
	ContactID          Opt[string] `json:"contactId"`
	TicketID           Opt[string] `json:"ticketId"`
	UserID             Opt[string] `json:"userId"`
	FromID             Opt[string] `json:"fromId"`
	ServiceID          Opt[string] `json:"serviceId"`
	TicketUserID       Opt[string] `json:"ticketUserId"`
	TicketDepartmentID Opt[string] `json:"ticketDepartmentId"`
	CreatedAt          Opt[string] `json:"createdAt"`
	UpdatedAt          Opt[string] `json:"updatedAt"`

	// Relations, present only when the query includes them.
	Contact Opt[IncludedContact] `json:"contact"`
	Ticket  Opt[IncludedTicket]  `json:"ticket"`
	From    Opt[IncludedContact] `json:"from"`
	User    Opt[IncludedUser]    `json:"user"`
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
