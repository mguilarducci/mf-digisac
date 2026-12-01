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
	Unread               *int
	Archived             bool
	Visible              *bool

	ArchivedAt        *time.Time
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	DeletedAt         *time.Time
	LastMessage       *MessageRef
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
	// Limit is the requested page size, coerced by paging.Limit.
	Limit int
	// PageToken resumes a list at the page it names; "" starts it.
	PageToken string
	// Service keeps the Contacts of one Service.
	Service string
	// Search keeps the Contacts whose three names, phone, e-mail or handle
	// hold it, ignoring case.
	Search string
	// Type keeps the Contacts of one Type; "" keeps every one.
	Type Type
}

// ErrInvalidType is a Type filter that is not one of ValidTypes, a usage
// error like paging's.
var ErrInvalidType = errors.New("invalid --type")

// ListQuery is a contacts list call checked and resolved to the page it
// fetches. Only ListParams.Resolve makes one.
type ListQuery struct {
	params ListParams
	tok    paging.Token
}

// Resolve checks p and resolves it to the page it asks for, without calling
// the API, so a command can report a usage error before it reads the
// credentials. A Type outside ValidTypes is ErrInvalidType, a negative limit
// paging.ErrInvalidLimit, and a page token the CLI did not make, or made for
// another limit or other filters, paging.ErrInvalidToken or
// paging.ErrTokenMismatch.
func (p ListParams) Resolve() (ListQuery, error) {
	if p.Type != "" && !p.Type.IsValid() {
		return ListQuery{}, fmt.Errorf("resolve contacts list: %w: %q", ErrInvalidType, p.Type)
	}
	limit, err := paging.Limit(p.Limit)
	if err != nil {
		return ListQuery{}, fmt.Errorf("resolve contacts list: %w", err)
	}
	tok, err := paging.Resume(p.PageToken, paging.Query{PerPage: limit, Filters: p.filters()})
	if err != nil {
		return ListQuery{}, fmt.Errorf("resolve contacts list: %w", err)
	}
	return ListQuery{params: p, tok: tok}, nil
}

// Service reads Contacts.
type Service interface {
	// Get returns the Contact id with its tags and custom fields. It returns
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
	if q.tok.Page < 1 {
		return paging.Page[Contact]{}, errors.New("list contacts: the query was not resolved with ListParams.Resolve")
	}
	p, tok := q.params, q.tok
	params := digisac.ListContactsParams{
		PageParams: digisac.PageParams{Page: tok.Page, PerPage: tok.PerPage},
		ServiceID:  p.Service,
		Search:     p.Search,
	}
	params.IsMe, params.IsGroup, params.IsBroadcast = typeFlags(p.Type)
	w, err := s.src.ListContacts(ctx, params)
	if err != nil {
		return paging.Page[Contact]{}, fmt.Errorf("list contacts: %w", err)
	}
	page := paging.Page[Contact]{Items: make([]Contact, 0, len(w.Data))}
	for _, wc := range w.Data {
		c, err := s.fromWire(wc)
		if err != nil {
			return paging.Page[Contact]{}, fmt.Errorf("list contacts: %w", err)
		}
		page.Items = append(page.Items, c)
	}
	if hasNext(tok, w) {
		page.Next = tok.Next().String()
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
	if p.Type != "" {
		f["type"] = string(p.Type)
	}
	return f
}

// typeFlags is the API flags that keep the Contacts of type t, the inverse
// of contactType: self wins over group, and group over broadcast.
func typeFlags(t Type) (isMe, isGroup, isBroadcast *bool) {
	yes, no := true, false
	switch t {
	case TypeSelf:
		return &yes, nil, nil
	case TypeGroup:
		return &no, &yes, nil
	case TypeBroadcast:
		return &no, &no, &yes
	case TypeIndividual:
		return &no, &no, &no
	}
	return nil, nil, nil
}

// hasNext tells whether a page follows the page tok fetched: by the API's
// lastPage when it sends one, else by whether the page is full.
func hasNext(tok paging.Token, w digisac.Page[digisac.Contact]) bool {
	if last, ok := w.LastPage.Get(); ok {
		return tok.Page < last
	}
	return len(w.Data) == tok.PerPage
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
		LastMessageAt:        parseTime(w.LastMessageAt),
		LastContactMessageAt: parseTime(w.LastContactMessageAt),
		Unread:               w.Unread.Ptr(),
		Archived:             archived,
		Visible:              w.Visible.Ptr(),
		ArchivedAt:           parseTime(w.ArchivedAt),
		CreatedAt:            parseTime(w.CreatedAt),
		UpdatedAt:            parseTime(w.UpdatedAt),
		DeletedAt:            parseTime(w.DeletedAt),
		LastMessage:          messageRef(w.LastMessageID),
		Status:               fromWire(w.Status, statusFromWire),
		Origin:               fromWire(w.Origin, originFromWire),
		Saved:                w.IsMyContact.Ptr(),
		HadChat:              w.HadChat.Ptr(),
		Silenced:             w.IsSilenced.Ptr(),
		Unsubscribed:         w.Unsubscribed.Ptr(),
		BotRunning:           data.BotIsRunning.Ptr(),
		Note:                 w.Note.Ptr(),
		AcceptedTermAt:       parseTime(w.AcceptedTermAt),
		HSMExpiresAt:         parseTime(w.HSMExpirationTime),
		DefaultUser:          idRef(w.DefaultUserID),
		DefaultDepartment:    idRef(w.DefaultDepartmentID),
		Person:               idRef(w.PersonID),
		Block:                block(w),
		Info:                 info(data.Info),
		WhatsApp:             whatsApp(data),
		Group:                group(data),
		Tags:                 tags(w.Tags.Value()),
		CustomFields:         customFields(w.CustomFields.Value()),
	}
	return c, nil
}

// fromWire converts a present raw enum value with enum.FromWire; an absent
// one is null, never unknown{}.
func fromWire[T ~string](raw digisac.Opt[string], table map[string]T) *T {
	r, ok := raw.Get()
	if !ok {
		return nil
	}
	v := enum.FromWire(r, table)
	return &v
}

// contactType tells the Type from the flags; self wins over group, and
// group over broadcast.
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

func serviceRef(w digisac.Contact) *Ref {
	included, hasIncluded := w.Service.Get()
	id, ok := w.ServiceID.Get()
	if !ok {
		id, ok = included.ID.Get()
	}
	if !ok {
		return nil
	}
	r := &Ref{ID: id}
	if hasIncluded {
		r.Name = included.Name.Ptr()
	}
	return r
}

func ticketRef(w digisac.Contact) *TicketRef {
	id, ok := w.CurrentTicketID.Get()
	if !ok {
		return nil
	}
	return &TicketRef{ID: id, Protocol: w.CurrentTicket.Value().Protocol.Ptr()}
}

func messageRef(id digisac.Opt[string]) *MessageRef {
	v, ok := id.Get()
	if !ok {
		return nil
	}
	return &MessageRef{ID: v}
}

// idRef is a reference whose name the call does not return.
func idRef(id digisac.Opt[string]) *Ref {
	v, ok := id.Get()
	if !ok {
		return nil
	}
	return &Ref{ID: v}
}

// block is null when the API says nothing about a block.
func block(w digisac.Contact) *Block {
	blocked, hasBlock := w.Block.Get()
	d, hasData := w.DataBlock.Get()
	if !hasBlock && !hasData {
		return nil
	}
	b := &Block{
		Blocked:     blocked,
		ByUser:      idRef(d.ByUserID),
		At:          parseTime(d.Date),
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
		SyncedAt:                   parseTime(d.GroupSyncedAt),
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
		out = append(out, CustomField{Name: name, Type: fromWire(f.Type, customFieldTypeFromWire), Value: value})
	}
	slices.SortFunc(out, func(a, b CustomField) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// parseTime is the API timestamp in UTC, or nil when it is absent or not
// RFC 3339.
func parseTime(raw digisac.Opt[string]) *time.Time {
	s, ok := raw.Get()
	if !ok {
		return nil
	}
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return nil
	}
	v = v.UTC()
	return &v
}
