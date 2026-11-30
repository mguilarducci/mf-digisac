// Package contact is the domain of the Contact: its model, the conversion
// from the API's wire object, its closed enums, its field list, and the rules
// between the API call and the model.
package contact

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/enum"
)

// Contact is a Contact as the CLI prints it. Fields lists every field with
// its JSON name and view; a nil pointer prints as null.
type Contact struct {
	ID                   string
	Name                 *string
	InternalName         *string
	AlternativeName      *string
	Type                 Type
	Phone                *string
	Email                *string
	Handle               *string
	Service              *Ref
	CurrentTicket        *TicketRef
	LastMessageAt        *time.Time
	LastContactMessageAt *time.Time
	Unread               int
	Archived             bool
	Visible              bool

	ArchivedAt        *time.Time
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	DeletedAt         *time.Time
	LastMessage       *MessageRef
	Status            Status
	Origin            *Origin
	Saved             bool
	HadChat           bool
	Silenced          bool
	Unsubscribed      bool
	BotRunning        bool
	Note              *string
	AcceptedTermAt    *time.Time
	HSMExpiresAt      *time.Time
	DefaultUser       *Ref
	DefaultDepartment *Ref
	Person            *Ref
	Block             *Block
	Info              *Info
	WhatsApp          *WhatsApp
	Group             *Group
	Tags              []Tag
	CustomFields      []CustomField
}

// Ref is a reference to another resource: its id, and its name when the
// same API call returns it (else null).
type Ref struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

// TicketRef is a reference to a Ticket, labelled by its protocol.
type TicketRef struct {
	ID       string  `json:"id"`
	Protocol *string `json:"protocol"`
}

// MessageRef is a reference to a Message.
type MessageRef struct {
	ID string `json:"id"`
}

// Block is whether a Contact is blocked, and how.
type Block struct {
	Blocked     bool        `json:"blocked"`
	Level       *BlockLevel `json:"level"`
	ByUser      *Ref        `json:"by_user"`
	At          *time.Time  `json:"at"`
	Description *string     `json:"description"`
}

// Info is the personal info a User filled in for a Contact.
type Info struct {
	Birthday *string `json:"birthday"`
	CPF      *string `json:"cpf"`
	RG       *string `json:"rg"`
	Gender   *string `json:"gender"`
	Email    *string `json:"email"`
	Phones   *string `json:"phones"`
	City     *string `json:"city"`
	State    *string `json:"state"`
	Company  *string `json:"company"`
}

// WhatsApp is a Contact's WhatsApp identity.
type WhatsApp struct {
	LID        *string `json:"lid"`
	JID        *string `json:"jid"`
	ValidPhone *string `json:"valid_phone"`
	Valid      *bool   `json:"valid"`
}

// Group is the settings of a group Contact.
type Group struct {
	Description                *string    `json:"description"`
	InviteURL                  *string    `json:"invite_url"`
	OnlyAdminCanSend           *bool      `json:"only_admin_can_send"`
	OnlyAdminCanEdit           *bool      `json:"only_admin_can_edit"`
	OnlyAdminCanAddMembers     *bool      `json:"only_admin_can_add_members"`
	OnlyAdminCanApproveMembers *bool      `json:"only_admin_can_approve_members"`
	SyncedAt                   *time.Time `json:"synced_at"`
}

// Tag is a tag a User put on a Contact.
type Tag struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

// CustomField is the value of one of the Account's custom fields on a
// Contact. Value is the field's JSON value as the API stores it.
type CustomField struct {
	Name  string          `json:"name"`
	Type  CustomFieldType `json:"type"`
	Value json.RawMessage `json:"value"`
}

// Source is what the service needs from the Digisac client.
type Source interface {
	GetContact(ctx context.Context, id string) (digisac.Contact, bool, error)
}

// Service reads Contacts.
type Service interface {
	// Get returns the Contact id with its tags and custom fields. It returns
	// digisac.ErrNotFound when the API has no such Contact, including a 200
	// with an empty body, digisac.ErrUnexpectedResponse when the answer
	// lacks the id or holds a malformed timestamp, and the client's other
	// sentinels as they are.
	Get(ctx context.Context, id string) (Contact, error)
}

type service struct {
	src Source
}

// NewService returns a Service that reads from src.
func NewService(src Source) Service {
	return &service{src: src}
}

func (s *service) Get(ctx context.Context, id string) (Contact, error) {
	w, found, err := s.src.GetContact(ctx, id)
	if err != nil {
		return Contact{}, fmt.Errorf("get contact %s: %w", id, err)
	}
	if !found {
		return Contact{}, fmt.Errorf("get contact %s: %w: the API answered with no contact", id, digisac.ErrNotFound)
	}
	return s.fromWire(w)
}

// fromWire turns the wire contact into the model. The id is required; every
// timestamp must parse.
func (s *service) fromWire(w digisac.Contact) (Contact, error) {
	if w.ID == "" {
		return Contact{}, fmt.Errorf("%w: contact has no id", digisac.ErrUnexpectedResponse)
	}
	t := timestamps{}
	c := Contact{
		ID:                   w.ID,
		Name:                 w.Name,
		InternalName:         w.InternalName,
		AlternativeName:      w.AlternativeName,
		Type:                 contactType(w),
		Phone:                w.Data.Number,
		Email:                w.Data.Email,
		Handle:               w.IDFromService,
		Service:              serviceRef(w),
		CurrentTicket:        ticketRef(w),
		LastMessageAt:        t.parse("lastMessageAt", w.LastMessageAt),
		LastContactMessageAt: t.parse("lastContactMessageAt", w.LastContactMessageAt),
		Unread:               w.Unread,
		Archived:             w.ArchivedAt != nil,
		Visible:              w.Visible,
		ArchivedAt:           t.parse("archivedAt", w.ArchivedAt),
		CreatedAt:            t.parse("createdAt", w.CreatedAt),
		UpdatedAt:            t.parse("updatedAt", w.UpdatedAt),
		DeletedAt:            t.parse("deletedAt", w.DeletedAt),
		Status:               enum.FromWire(deref(w.Status), statusFromWire),
		Saved:                w.IsMyContact,
		HadChat:              w.HadChat,
		Silenced:             w.IsSilenced,
		Unsubscribed:         w.Unsubscribed,
		BotRunning:           w.Data.BotIsRunning,
		Note:                 w.Note,
		AcceptedTermAt:       t.parse("acceptedTermAt", w.AcceptedTermAt),
		HSMExpiresAt:         t.parse("hsmExpirationTime", w.HSMExpirationTime),
		DefaultUser:          idRef(w.DefaultUserID),
		DefaultDepartment:    idRef(w.DefaultDepartmentID),
		Person:               idRef(w.PersonID),
		Block:                block(w, &t),
		Info:                 info(w.Data.Info),
		WhatsApp:             whatsApp(w.Data),
		Group:                group(w.Data, &t),
		Tags:                 tags(w.Tags),
		CustomFields:         customFields(w.CustomFields),
	}
	if w.LastMessageID != nil {
		c.LastMessage = &MessageRef{ID: *w.LastMessageID}
	}
	if w.Origin != nil {
		o := enum.FromWire(*w.Origin, originFromWire)
		c.Origin = &o
	}
	if t.err != nil {
		return Contact{}, fmt.Errorf("%w: contact %s: %w", digisac.ErrUnexpectedResponse, w.ID, t.err)
	}
	return c, nil
}

// contactType tells the Type from the flags; self wins over group, and
// group over broadcast.
func contactType(w digisac.Contact) Type {
	switch {
	case w.IsMe:
		return TypeSelf
	case w.IsGroup:
		return TypeGroup
	case w.IsBroadcast:
		return TypeBroadcast
	default:
		return TypeIndividual
	}
}

func serviceRef(w digisac.Contact) *Ref {
	if w.ServiceID == "" && w.Service == nil {
		return nil
	}
	r := &Ref{ID: w.ServiceID}
	if w.Service != nil {
		r.Name = w.Service.Name
		if r.ID == "" {
			r.ID = w.Service.ID
		}
	}
	return r
}

func ticketRef(w digisac.Contact) *TicketRef {
	if w.CurrentTicketID == nil {
		return nil
	}
	r := &TicketRef{ID: *w.CurrentTicketID}
	if w.CurrentTicket != nil {
		r.Protocol = w.CurrentTicket.Protocol
	}
	return r
}

// idRef is a reference whose name the call does not return.
func idRef(id *string) *Ref {
	if id == nil {
		return nil
	}
	return &Ref{ID: *id}
}

// block is null when the API says nothing about a block.
func block(w digisac.Contact, t *timestamps) *Block {
	if w.Block == nil && w.DataBlock == nil {
		return nil
	}
	b := &Block{Blocked: deref(w.Block)}
	if d := w.DataBlock; d != nil {
		if d.Level != nil {
			l := enum.FromWire(string(*d.Level), blockLevelFromWire)
			b.Level = &l
		}
		b.ByUser = idRef(d.ByUserID)
		b.At = t.parse("dataBlock.date", d.Date)
		b.Description = d.Description
	}
	return b
}

func info(w *digisac.ContactInfo) *Info {
	if w == nil {
		return nil
	}
	return &Info{
		Birthday: w.Birthday, CPF: w.CPF, RG: w.RG, Gender: w.Gender, Email: w.Email,
		Phones: w.PhoneNumbers, City: w.City, State: w.State, Company: w.Company,
	}
}

// whatsApp is null when the API sends none of its keys.
func whatsApp(d digisac.ContactData) *WhatsApp {
	if d.LIDID == nil && d.JIDID == nil && d.ValidNumber == nil && d.Valid == nil {
		return nil
	}
	return &WhatsApp{LID: d.LIDID, JID: d.JIDID, ValidPhone: d.ValidNumber, Valid: d.Valid}
}

// group is null when the API sends neither group settings nor a sync time.
func group(d digisac.ContactData, t *timestamps) *Group {
	if d.GroupSettings == nil && d.GroupSyncedAt == nil {
		return nil
	}
	g := &Group{SyncedAt: t.parse("data.groupSyncedAt", d.GroupSyncedAt)}
	if s := d.GroupSettings; s != nil {
		g.Description = s.Description
		g.InviteURL = s.InviteURL
		g.OnlyAdminCanSend = s.OnlyAdminCanSend
		g.OnlyAdminCanEdit = s.OnlyAdminCanEditProperties
		g.OnlyAdminCanAddMembers = s.OnlyAdminCanAddMembers
		g.OnlyAdminCanApproveMembers = s.OnlyAdminCanApproveMembers
	}
	return g
}

func tags(w []digisac.Tag) []Tag {
	out := make([]Tag, 0, len(w))
	for _, t := range w {
		out = append(out, Tag{ID: t.ID, Name: t.Label})
	}
	return out
}

// customFields lists the custom fields by name, so the order is stable.
func customFields(w map[string]digisac.CustomField) []CustomField {
	out := make([]CustomField, 0, len(w))
	for key, f := range w {
		name := f.Name
		if name == "" {
			name = key
		}
		value := f.Value
		if len(value) == 0 {
			value = json.RawMessage("null")
		}
		out = append(out, CustomField{
			Name:  name,
			Type:  enum.FromWire(deref(f.Type), customFieldTypeFromWire),
			Value: value,
		})
	}
	slices.SortFunc(out, func(a, b CustomField) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// timestamps parses the API's timestamps into UTC and keeps the first error.
type timestamps struct {
	err error
}

func (t *timestamps) parse(key string, raw *string) *time.Time {
	if raw == nil {
		return nil
	}
	v, err := time.Parse(time.RFC3339Nano, *raw)
	if err != nil {
		if t.err == nil {
			t.err = fmt.Errorf("%s is not an RFC 3339 time: %w", key, err)
		}
		return nil
	}
	v = v.UTC()
	return &v
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
