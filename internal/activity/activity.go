// Package activity is the domain of the Activity: the Messages, Comments and
// Events Digisac stores as message records. It holds their models, the
// conversion from the API's wire record, the closed enums, the field lists,
// and the rules between the API call and the model.
package activity

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/schema"
)

// Base is what every Activity starts with: the Concise base (id, timestamp,
// contact, ticket, author, text) and the fields every Detailed view adds. A
// nil pointer prints as null.
type Base struct {
	ID        string
	Timestamp time.Time
	Contact   *schema.Ref
	Ticket    *schema.TicketRef
	Author    Author
	Text      *string

	CreatedAt        *time.Time
	UpdatedAt        *time.Time
	Service          *schema.Ref
	TicketUser       *schema.Ref
	TicketDepartment *schema.Ref
	DeletedAt        *time.Time
}

// Comment is an internal note a User wrote on a Contact's Timeline: the
// Activity base only, with an author that is always a User.
type Comment struct {
	Base
}

// Author is who wrote an Activity. It is never null: Kind says which noun ID
// points to, and ID and Name are null when the record does not say.
type Author struct {
	Kind AuthorKind `json:"kind"`
	ID   *string    `json:"id"`
	Name *string    `json:"name"`
}

// AuthorKind is which kind of author wrote an Activity.
type AuthorKind string

// The author kinds.
const (
	AuthorKindContact AuthorKind = "contact"
	AuthorKindUser    AuthorKind = "user"
	AuthorKindBot     AuthorKind = "bot"
	AuthorKindDigisac AuthorKind = "digisac"
)

// ValidAuthorKinds lists every AuthorKind.
func ValidAuthorKinds() []AuthorKind {
	return []AuthorKind{AuthorKindContact, AuthorKindUser, AuthorKindBot, AuthorKindDigisac}
}

// IsValid reports whether k is a known AuthorKind.
func (k AuthorKind) IsValid() bool { return slices.Contains(ValidAuthorKinds(), k) }

// Source is what the service needs from the Digisac client.
type Source interface {
	GetMessage(ctx context.Context, id string) (digisac.Message, bool, error)
	GetMessageWithReactions(ctx context.Context, id string) (digisac.Message, bool, error)
	ListMessages(ctx context.Context, p digisac.ListMessagesParams) (digisac.Page[digisac.Message], error)
	DownloadFile(ctx context.Context, signedURL string) (io.ReadCloser, error)
}

// Service reads Activities.
type Service interface {
	// GetComment returns the Comment id. It returns digisac.ErrNotFound when
	// the API has no such record, including a 200 with an empty body, or when
	// the record is not a Comment; digisac.ErrUnexpectedResponse when it lacks
	// a usable id or timestamp; and the client's other sentinels as they are.
	// Any other key that is absent or malformed prints as null.
	GetComment(ctx context.Context, id string) (Comment, error)
	// ListComments returns the page q resolved to of the Comments of its
	// Contact or Ticket in its Time window, oldest first. A record that
	// lacks a usable id or timestamp is digisac.ErrUnexpectedResponse.
	ListComments(ctx context.Context, q ListQuery) (paging.Page[Comment], error)
	// GetEvent returns the Event id. It returns digisac.ErrNotFound when the
	// API has no such record, including a 200 with an empty body, or when
	// the record is not an Event; digisac.ErrUnexpectedResponse when it
	// lacks a usable id or timestamp; and the client's other sentinels as
	// they are. Any other key that is absent or malformed prints as null.
	GetEvent(ctx context.Context, id string) (Event, error)
	// ListEvents returns the page q resolved to of the Events of its Contact
	// or Ticket in its Time window, oldest first. A record that lacks a
	// usable id or timestamp is digisac.ErrUnexpectedResponse.
	ListEvents(ctx context.Context, q ListQuery) (paging.Page[Event], error)
	// GetMessage returns the Message id with its reactions. It returns
	// digisac.ErrNotFound when the API has no such record, including a 200
	// with an empty body, or when the record is a Comment or an Event;
	// digisac.ErrUnexpectedResponse when it lacks a usable id or timestamp;
	// and the client's other sentinels as they are. Any other key that is
	// absent or malformed prints as null, and an unknown enum value as
	// unknown{<raw>}.
	GetMessage(ctx context.Context, id string) (Message, error)
	// ListMessages returns the page q resolved to of the Messages of its
	// Contact or Ticket in its Time window, oldest first, of its author
	// only when MessageListParams set one. Reactions are left nil. A record
	// that lacks a usable id or timestamp is digisac.ErrUnexpectedResponse.
	ListMessages(ctx context.Context, q ListQuery) (paging.Page[Message], error)
	// Timeline returns the page q resolved to of every Activity of its
	// Contact or Ticket in its Time window, oldest first, each classified
	// once, in the API's order. A record that lacks a usable id or
	// timestamp is digisac.ErrUnexpectedResponse.
	Timeline(ctx context.Context, q ListQuery) (paging.Page[TimelineItem], error)
	// File opens the File of the Message id. It reads the Message with its
	// file include and returns ErrNoFile when it has none. It returns
	// digisac.ErrNotFound as GetMessage does; digisac.ErrUnexpectedResponse
	// when the File lacks a usable signed URL or public file name; and the
	// client's other sentinels as they are. It fetches the signed URL the
	// API returned for this Message, without the Digisac token, and never
	// writes to disk: the caller reads and closes the content.
	File(ctx context.Context, id string) (Download, error)
}

type service struct {
	src Source
}

// NewService returns a Service that reads from src.
func NewService(src Source) Service {
	return &service{src: src}
}

func (s *service) GetComment(ctx context.Context, id string) (Comment, error) {
	w, err := s.get(ctx, id)
	if err != nil {
		return Comment{}, fmt.Errorf("get comment %s: %w", id, err)
	}
	if !isComment(w) {
		return Comment{}, fmt.Errorf("get comment %s: %w: the record is not a comment", id, digisac.ErrNotFound)
	}
	return s.commentFromWire(w)
}

// get reads the record id; an empty answer is digisac.ErrNotFound.
func (s *service) get(ctx context.Context, id string) (digisac.Message, error) {
	w, found, err := s.src.GetMessage(ctx, id)
	if err != nil {
		return digisac.Message{}, fmt.Errorf("read record: %w", err)
	}
	if !found {
		return digisac.Message{}, fmt.Errorf("%w: the API answered with no record", digisac.ErrNotFound)
	}
	return w, nil
}

// isComment tells a Comment record by the rule of the comments list's
// where, NULLs included, so get and list agree: isComment true or type
// comment, with a type that is set (SQL's NOT IN keeps no NULL) and not an
// Event's, whose type wins over the mark, so no record is both.
func isComment(w digisac.Message) bool {
	return hasType(w) && (w.IsComment.Value() || w.Type.Value() == digisac.TypeComment) && !isEvent(w)
}

// hasType reports whether the record's type is set: not absent and not
// null, as a SQL column is not NULL. A value of the wrong JSON type is set.
func hasType(w digisac.Message) bool {
	_, ok := w.Type.Get()
	return ok || w.Type.Malformed()
}

func (s *service) commentFromWire(w digisac.Message) (Comment, error) {
	b, err := baseFromWire(w, Author{Kind: AuthorKindUser, ID: w.UserID.Ptr(), Name: userName(w)})
	if err != nil {
		return Comment{}, err
	}
	return Comment{Base: b}, nil
}

// baseFromWire turns the wire record into the Activity base, with the author
// the caller derived for the record's kind. Only the id and the timestamp
// are required; any other key that is absent, null, of the wrong JSON type
// or (for a timestamp) unparsable becomes null.
func baseFromWire(w digisac.Message, author Author) (Base, error) {
	id := w.ID.Value()
	if id == "" {
		return Base{}, fmt.Errorf("%w: record has no id", digisac.ErrUnexpectedResponse)
	}
	ts := w.Timestamp.Ptr()
	if ts == nil {
		return Base{}, fmt.Errorf("%w: record %s has no usable timestamp", digisac.ErrUnexpectedResponse, id)
	}
	return Base{
		ID:               id,
		Timestamp:        *ts,
		Contact:          contactRef(w),
		Ticket:           ticketRef(w),
		Author:           author,
		Text:             w.Text.Ptr(),
		CreatedAt:        w.CreatedAt.Ptr(),
		UpdatedAt:        w.UpdatedAt.Ptr(),
		Service:          schema.RefTo(w.ServiceID.Get()),
		TicketUser:       schema.RefTo(w.TicketUserID.Get()),
		TicketDepartment: schema.RefTo(w.TicketDepartmentID.Get()),
		DeletedAt:        w.DeletedAt.Ptr(),
	}, nil
}

// userName is the name of the record's User, when the user include brings
// it.
func userName(w digisac.Message) *string {
	if _, ok := w.UserID.Get(); !ok {
		return nil
	}
	return w.User.Value().Name.Ptr()
}

func contactRef(w digisac.Message) *schema.Ref {
	id, ok := w.ContactID.Get()
	if !ok {
		return nil
	}
	return &schema.Ref{ID: id, Name: w.Contact.Value().Name.Ptr()}
}

func ticketRef(w digisac.Message) *schema.TicketRef {
	id, ok := w.TicketID.Get()
	if !ok {
		return nil
	}
	return &schema.TicketRef{ID: id, Protocol: w.Ticket.Value().Protocol.Ptr()}
}
