// Package contact is the domain of the Contact: its model, the conversion
// from the API's wire object, its closed enums, its field list, and the rules
// between the API call and the model.
package contact

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/enum"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/schema"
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
	Service              *schema.Ref
	CurrentTicket        *schema.TicketRef
	LastMessageAt        *time.Time
	LastContactMessageAt *time.Time
	Unread               *int
	Archived             bool
	Visible              *bool

	ArchivedAt        *time.Time
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	DeletedAt         *time.Time
	LastMessage       *schema.MessageRef
	Status            *Status
	Origin            *Origin
	Saved             *bool
	HadChat           *bool
	Silenced          *bool
	Unsubscribed      *bool
	BotRunning        *bool
	Note              *string
	AcceptedTermAt    *time.Time
	HSMExpiresAt      *time.Time
	DefaultUser       *schema.Ref
	DefaultDepartment *schema.Ref
	Person            *schema.Ref
	Block             *Block
	Info              *Info
	WhatsApp          *WhatsApp
	Group             *Group
	Tags              []Tag
	CustomFields      []CustomField
}

// Block is whether a Contact is blocked, and how.
type Block struct {
	Blocked     *bool       `json:"blocked"`
	Level       *BlockLevel `json:"level"`
	ByUser      *schema.Ref `json:"by_user"`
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
	Name  string           `json:"name"`
	Type  *CustomFieldType `json:"type"`
	Value json.RawMessage  `json:"value"`
}

// Source is what the service needs from the Digisac client.
type Source interface {
	GetContact(ctx context.Context, id string) (digisac.Contact, bool, error)
	ListContacts(ctx context.Context, p digisac.ListContactsParams) (digisac.Page[digisac.Contact], error)
}

// ListParams is what contacts list asks for. A zero filter leaves it out.
type ListParams struct {
	// Limit is the page size sent to the API as given; nil sends none.
	Limit *int
	// PageToken resumes a list at the page it names; "" starts it.
	PageToken string
	// Service keeps the Contacts of one Service.
	Service string
	// Search keeps the Contacts whose three names, phone, e-mail or handle
	// hold it, ignoring case.
	Search string
	// Type keeps the Contacts of one Type; nil keeps every one. A Type
	// given empty is no Type: a *TypeError.
	Type *Type
}

// ErrInvalidType is a type filter that is no Type, as a *TypeError.
var ErrInvalidType = errors.New("invalid contact type")

// TypeError is a type filter that is no Type: Value is the one given. It is
// ErrInvalidType.
type TypeError struct {
	Value Type
}

func (e *TypeError) Error() string {
	return fmt.Sprintf("%s %q", ErrInvalidType, e.Value)
}

func (e *TypeError) Unwrap() error { return ErrInvalidType }

// ListQuery is a contacts list call checked and resolved to the page it
// fetches. Only ListParams.Resolve makes one.
type ListQuery struct {
	params ListParams
	tok    paging.Token
}

// Resolve checks p and resolves it to the page it asks for, without calling
// the API, so a command can report a usage error before it reads the
// credentials. A type filter that is no Type is ErrInvalidType, and a page
// token the CLI did not make, or made for another limit or other filters,
// paging.ErrInvalidToken or paging.ErrTokenMismatch.
func (p ListParams) Resolve() (ListQuery, error) {
	if p.Type != nil && !p.Type.IsValid() {
		return ListQuery{}, fmt.Errorf("resolve contacts list: %w", &TypeError{Value: *p.Type})
	}
	tok, err := paging.Resume(p.PageToken, paging.Query{PerPage: p.Limit, Filters: p.filters()})
	if err != nil {
		return ListQuery{}, fmt.Errorf("resolve contacts list: %w", err)
	}
	// The list has no Time window: a token with bounds would make the page
	// report a window the request never sent.
	if tok.Since != nil || tok.Until != nil {
		return ListQuery{}, fmt.Errorf("resolve contacts list: %w", &paging.InputError{
			Input: paging.InputPageToken, Err: paging.ErrTokenMismatch, Reason: "it was made with a time window, and this list has none",
		})
	}
	return ListQuery{params: p, tok: tok}, nil
}

// Service reads Contacts.
type Service interface {
	// Get returns the Contact id with its tags and custom fields. It returns
	// digisac.ErrInvalidID for an id that is not a UUID, before any request,
	// digisac.ErrNotFound when the API has no such Contact, including a 200
	// with an empty body, digisac.ErrUnexpectedResponse when the answer
	// lacks a usable id, and the client's other sentinels as they are. Any
	// other key that is absent or malformed prints as null.
	Get(ctx context.Context, id string) (Contact, error)
	// List returns the page q resolved to of every Contact of the Account
	// that its filters keep, oldest first, with no Time window. A Contact
	// that lacks a usable id is digisac.ErrUnexpectedResponse.
	List(ctx context.Context, q ListQuery) (paging.Page[Contact], error)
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

func (s *service) List(ctx context.Context, q ListQuery) (paging.Page[Contact], error) {
	p, tok := q.params, q.tok
	params := digisac.ListContactsParams{
		PageParams: digisac.PageParams{Page: tok.Page, PerPage: tok.PerPage},
		ServiceID:  p.Service,
		Search:     p.Search,
	}
	if p.Type != nil {
		params.Where = typeWheres[*p.Type]
	}
	w, err := s.src.ListContacts(ctx, params)
	if err != nil {
		return paging.Page[Contact]{}, fmt.Errorf("list contacts: %w", err)
	}
	last, hasLast := w.LastPage.Get()
	page, err := paging.PageOf(tok, w.Data, last, hasLast, s.fromWire)
	if err != nil {
		return paging.Page[Contact]{}, fmt.Errorf("list contacts: %w", err)
	}
	return page, nil
}

// filters is p's filters in canonical form, as the page token holds them:
// one key per filter set, with its value as given.
func (p ListParams) filters() map[string]string {
	f := map[string]string{}
	if p.Service != "" {
		f["service"] = p.Service
	}
	if p.Search != "" {
		f["search"] = p.Search
	}
	if p.Type != nil {
		f["type"] = string(*p.Type)
	}
	return f
}

// typeWheres is the where --type sends the API for each Type. It states
// contactType's rule again, as the API's SQL reads it (self wins over group,
// and group over broadcast), and disagrees with it only on a null flag, which
// no SQL comparison keeps: contactType reads a null flag as false, but a
// Contact with one is missing from every --type list whose where names that
// flag. A Contact with isMe null and isGroup true prints as group, yet --type
// group (isMe = false) does not return it; one with every flag null prints as
// individual, yet no --type returns it.
var typeWheres = map[Type][]digisac.Cond{
	TypeSelf:       {digisac.Eq(digisac.ColumnIsMe, "true")},
	TypeGroup:      {digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "true")},
	TypeBroadcast:  {digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "false"), digisac.Eq(digisac.ColumnIsBroadcast, "true")},
	TypeIndividual: {digisac.Eq(digisac.ColumnIsMe, "false"), digisac.Eq(digisac.ColumnIsGroup, "false"), digisac.Eq(digisac.ColumnIsBroadcast, "false")},
}

// fromWire turns the wire contact into the model. Only the id is required;
// any other key that is absent, null, of the wrong JSON type or (for a
// timestamp) unparsable becomes null.
func (s *service) fromWire(w digisac.Contact) (Contact, error) {
	id := w.ID.Value()
	if id == "" {
		return Contact{}, fmt.Errorf("%w: contact has no id", digisac.ErrUnexpectedResponse)
	}
	data := w.Data.Value()
	_, archived := w.ArchivedAt.Get()
	c := Contact{
		ID:                   id,
		Name:                 w.Name.Ptr(),
		InternalName:         w.InternalName.Ptr(),
		AlternativeName:      w.AlternativeName.Ptr(),
		Type:                 contactType(w),
		Phone:                data.Number.Ptr(),
		Email:                data.Email.Ptr(),
		Handle:               w.IDFromService.Ptr(),
		Service:              serviceRef(w),
		CurrentTicket:        ticketRef(w),
		LastMessageAt:        w.LastMessageAt.Ptr(),
		LastContactMessageAt: w.LastContactMessageAt.Ptr(),
		Unread:               w.Unread.Ptr(),
		Archived:             archived,
		Visible:              w.Visible.Ptr(),
		ArchivedAt:           w.ArchivedAt.Ptr(),
		CreatedAt:            w.CreatedAt.Ptr(),
		UpdatedAt:            w.UpdatedAt.Ptr(),
		DeletedAt:            w.DeletedAt.Ptr(),
		LastMessage:          schema.MessageRefTo(w.LastMessageID.Get()),
		Status:               enum.FromWirePtr(w.Status.Get, statusFromWire),
		Origin:               enum.FromWirePtr(w.Origin.Get, originFromWire),
		Saved:                w.IsMyContact.Ptr(),
		HadChat:              w.HadChat.Ptr(),
		Silenced:             w.IsSilenced.Ptr(),
		Unsubscribed:         w.Unsubscribed.Ptr(),
		BotRunning:           data.BotIsRunning.Ptr(),
		Note:                 w.Note.Ptr(),
		AcceptedTermAt:       w.AcceptedTermAt.Ptr(),
		HSMExpiresAt:         w.HSMExpirationTime.Ptr(),
		DefaultUser:          schema.RefTo(w.DefaultUserID.Get()),
		DefaultDepartment:    schema.RefTo(w.DefaultDepartmentID.Get()),
		Person:               schema.RefTo(w.PersonID.Get()),
		Block:                block(w),
		Info:                 info(data.Info),
		WhatsApp:             whatsApp(data),
		Group:                group(data),
		Tags:                 tags(w.Tags.Value()),
		CustomFields:         customFields(w.CustomFields.Value()),
	}
	return c, nil
}

// contactType is the Contact's Type: isMe gives self, else isGroup gives
// group, else isBroadcast gives broadcast, else individual. A flag that is
// absent, null or not a boolean is false.
func contactType(w digisac.Contact) Type {
	switch {
	case w.IsMe.Value():
		return TypeSelf
	case w.IsGroup.Value():
		return TypeGroup
	case w.IsBroadcast.Value():
		return TypeBroadcast
	default:
		return TypeIndividual
	}
}

func serviceRef(w digisac.Contact) *schema.Ref {
	included, hasIncluded := w.Service.Get()
	id, ok := w.ServiceID.Get()
	if !ok {
		id, ok = included.ID.Get()
	}
	if !ok {
		return nil
	}
	r := &schema.Ref{ID: id}
	if hasIncluded {
		r.Name = included.Name.Ptr()
	}
	return r
}

// ticketRef takes the ticket's id from currentTicketId, else from the
// included ticket, as serviceRef does for the service.
func ticketRef(w digisac.Contact) *schema.TicketRef {
	included := w.CurrentTicket.Value()
	id, ok := w.CurrentTicketID.Get()
	if !ok {
		id, ok = included.ID.Get()
	}
	if !ok {
		return nil
	}
	return &schema.TicketRef{ID: id, Protocol: included.Protocol.Ptr()}
}

// block is null when the API says nothing about a block.
func block(w digisac.Contact) *Block {
	_, hasBlock := w.Block.Get()
	d, hasData := w.DataBlock.Get()
	if !hasBlock && !hasData {
		return nil
	}
	b := &Block{
		Blocked:     w.Block.Ptr(),
		ByUser:      schema.RefTo(d.ByUserID.Get()),
		At:          d.Date.Ptr(),
		Description: d.Description.Ptr(),
	}
	if raw, ok := d.Level.Get(); ok {
		l := enum.FromWire(string(raw), blockLevelFromWire)
		b.Level = &l
	}
	return b
}

func info(o digisac.Opt[digisac.ContactInfo]) *Info {
	w, ok := o.Get()
	if !ok {
		return nil
	}
	return &Info{
		Birthday: w.Birthday.Ptr(), CPF: w.CPF.Ptr(), RG: w.RG.Ptr(), Gender: w.Gender.Ptr(),
		Email: w.Email.Ptr(), Phones: w.PhoneNumbers.Ptr(), City: w.City.Ptr(), State: w.State.Ptr(),
		Company: w.Company.Ptr(),
	}
}

// whatsApp is null when the API sends none of its keys.
func whatsApp(d digisac.ContactData) *WhatsApp {
	wa := WhatsApp{LID: d.LIDID.Ptr(), JID: d.JIDID.Ptr(), ValidPhone: d.ValidNumber.Ptr(), Valid: d.Valid.Ptr()}
	if wa == (WhatsApp{}) {
		return nil
	}
	return &wa
}

// group is null when the API sends neither group settings nor a sync time.
func group(d digisac.ContactData) *Group {
	settings, hasSettings := d.GroupSettings.Get()
	_, hasSync := d.GroupSyncedAt.Get()
	if !hasSettings && !hasSync {
		return nil
	}
	return &Group{
		Description:                settings.Description.Ptr(),
		InviteURL:                  settings.InviteURL.Ptr(),
		OnlyAdminCanSend:           settings.OnlyAdminCanSend.Ptr(),
		OnlyAdminCanEdit:           settings.OnlyAdminCanEditProperties.Ptr(),
		OnlyAdminCanAddMembers:     settings.OnlyAdminCanAddMembers.Ptr(),
		OnlyAdminCanApproveMembers: settings.OnlyAdminCanApproveMembers.Ptr(),
		SyncedAt:                   d.GroupSyncedAt.Ptr(),
	}
}

// tags lists the tags that have an id; a malformed entry is skipped.
func tags(w []digisac.Opt[digisac.IncludedTag]) []Tag {
	out := make([]Tag, 0, len(w))
	for _, o := range w {
		t, ok := o.Get()
		id, hasID := t.ID.Get()
		if !ok || !hasID {
			continue
		}
		out = append(out, Tag{ID: id, Name: t.Label.Ptr()})
	}
	return out
}

// customFields lists the custom fields by name, so the order is stable. A
// malformed entry is skipped.
func customFields(w map[string]digisac.Opt[digisac.ContactCustomField]) []CustomField {
	out := make([]CustomField, 0, len(w))
	for key, o := range w {
		f, ok := o.Get()
		if !ok {
			continue
		}
		name, ok := f.Name.Get()
		if !ok || name == "" {
			name = key
		}
		value := f.Value
		if len(value) == 0 {
			value = json.RawMessage("null")
		}
		out = append(out, CustomField{Name: name, Type: enum.FromWirePtr(f.Type.Get, customFieldTypeFromWire), Value: value})
	}
	slices.SortFunc(out, func(a, b CustomField) int { return strings.Compare(a.Name, b.Name) })
	return out
}
