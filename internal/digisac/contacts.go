package digisac

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// Contact is a contact as GET /contacts and GET /contacts/:id return it,
// with the keys the CLI reads. Every key decodes leniently (see Opt), so an
// odd value never fails the contact; the domain checks the id.
type Contact struct {
	ID                   Opt[string]           `json:"id"`
	IDFromService        Opt[string]           `json:"idFromService"`
	Name                 Opt[string]           `json:"name"`
	InternalName         Opt[string]           `json:"internalName"`
	AlternativeName      Opt[string]           `json:"alternativeName"`
	IsGroup              Opt[bool]             `json:"isGroup"`
	IsBroadcast          Opt[bool]             `json:"isBroadcast"`
	IsMe                 Opt[bool]             `json:"isMe"`
	IsMyContact          Opt[bool]             `json:"isMyContact"`
	HadChat              Opt[bool]             `json:"hadChat"`
	Visible              Opt[bool]             `json:"visible"`
	Status               Opt[string]           `json:"status"`
	IsSilenced           Opt[bool]             `json:"isSilenced"`
	Data                 Opt[ContactData]      `json:"data"`
	Note                 Opt[string]           `json:"note"`
	Unread               Opt[int]              `json:"unread"`
	LastMessageAt        Time                  `json:"lastMessageAt"`
	Unsubscribed         Opt[bool]             `json:"unsubscribed"`
	LastContactMessageAt Time                  `json:"lastContactMessageAt"`
	AcceptedTermAt       Time                  `json:"acceptedTermAt"`
	HSMExpirationTime    Time                  `json:"hsmExpirationTime"`
	Block                Opt[bool]             `json:"block"`
	DataBlock            Opt[ContactDataBlock] `json:"dataBlock"`
	Origin               Opt[string]           `json:"origin"`
	ArchivedAt           Time                  `json:"archivedAt"`
	ServiceID            Opt[string]           `json:"serviceId"`
	DefaultDepartmentID  Opt[string]           `json:"defaultDepartmentId"`
	DefaultUserID        Opt[string]           `json:"defaultUserId"`
	CurrentTicketID      Opt[string]           `json:"currentTicketId"`
	LastMessageID        Opt[string]           `json:"lastMessageId"`
	PersonID             Opt[string]           `json:"personId"`
	CreatedAt            Time                  `json:"createdAt"`
	UpdatedAt            Time                  `json:"updatedAt"`
	DeletedAt            Time                  `json:"deletedAt"`

	// Relations, present only when the query includes them.
	Service       Opt[IncludedService]                    `json:"service"`
	CurrentTicket Opt[IncludedTicket]                     `json:"currentTicket"`
	Tags          Opt[[]Opt[IncludedTag]]                 `json:"tags"`
	CustomFields  Opt[map[string]Opt[ContactCustomField]] `json:"customFields"`
}

// ContactData is the data object of a Contact.
type ContactData struct {
	Number        Opt[string]               `json:"number"`
	Email         Opt[string]               `json:"email"`
	BotIsRunning  Opt[bool]                 `json:"botIsRunning"`
	LIDID         Opt[string]               `json:"lidId"`
	JIDID         Opt[string]               `json:"jidId"`
	ValidNumber   Opt[string]               `json:"validNumber"`
	Valid         Opt[bool]                 `json:"valid"`
	Info          Opt[ContactInfo]          `json:"info"`
	GroupSyncedAt Time                      `json:"groupSyncedAt"`
	GroupSettings Opt[ContactGroupSettings] `json:"groupSettings"`
}

// ContactInfo is the personal info a User filled in for a Contact.
type ContactInfo struct {
	Birthday     Opt[string] `json:"birthday"`
	CPF          Opt[string] `json:"cpf"`
	RG           Opt[string] `json:"rg"`
	Gender       Opt[string] `json:"gender"`
	Email        Opt[string] `json:"email"`
	PhoneNumbers Opt[string] `json:"phoneNumbers"`
	City         Opt[string] `json:"city"`
	State        Opt[string] `json:"state"`
	Company      Opt[string] `json:"company"`
}

// ContactGroupSettings is the settings of a group Contact.
type ContactGroupSettings struct {
	InviteURL                  Opt[string] `json:"inviteUrl"`
	OnlyAdminCanSend           Opt[bool]   `json:"onlyAdminCanSend"`
	OnlyAdminCanEditProperties Opt[bool]   `json:"onlyAdminCanEditProperties"`
	OnlyAdminCanAddMembers     Opt[bool]   `json:"onlyAdminCanAddMembers"`
	OnlyAdminCanApproveMembers Opt[bool]   `json:"onlyAdminCanApproveMembers"`
	Description                Opt[string] `json:"description"`
}

// ContactDataBlock is how and by whom a Contact was blocked. Level is the
// API's numeric code.
type ContactDataBlock struct {
	Level       Opt[Scalar] `json:"level"`
	ByUserID    Opt[string] `json:"byUserId"`
	Date        Time        `json:"date"`
	Description Opt[string] `json:"description"`
}

// IncludedService is the service of a record, as an include brings it.
type IncludedService struct {
	ID   Opt[string] `json:"id"`
	Name Opt[string] `json:"name"`
}

// IncludedTicket is the ticket of a record, as an include brings it.
type IncludedTicket struct {
	ID       Opt[string] `json:"id"`
	Protocol Opt[string] `json:"protocol"`
}

// IncludedTag is a tag of a record, as an include brings it. The API names
// a tag by its label.
type IncludedTag struct {
	ID    Opt[string] `json:"id"`
	Label Opt[string] `json:"label"`
}

// ContactCustomField is one custom field of a Contact as formatCustomFields
// answers it. Value is the field's JSON value as the API sent it.
type ContactCustomField struct {
	Name  Opt[string]     `json:"name"`
	Type  Opt[string]     `json:"type"`
	Value json.RawMessage `json:"value"`
}

// ListContactsParams selects one page of contacts. An empty string or a nil
// flag leaves that filter out.
type ListContactsParams struct {
	PageParams

	// ServiceID keeps the contacts of one service.
	ServiceID string
	// Search keeps the contacts whose name, internal name, alternative
	// name, number, e-mail or idFromService holds it, ignoring case.
	Search string
	// IsMe, IsGroup and IsBroadcast keep the contacts whose flag has this
	// value.
	IsMe        *bool
	IsGroup     *bool
	IsBroadcast *bool
}

// contactSearchKeys are the keys a Contact search matches, in the API's where
// syntax.
var contactSearchKeys = []string{"name", "internalName", "alternativeName", "data.number", "data.email", "idFromService"}

// ListContacts returns one page of contacts with their service and current
// ticket, oldest first (GET /api/v1/contacts).
func (c *Client) ListContacts(ctx context.Context, p ListContactsParams) (Page[Contact], error) {
	q := url.Values{}
	q.Set("include[0]", "service")
	q.Set("include[1]", "currentTicket")
	q.Set("order[0][0]", "createdAt")
	q.Set("order[0][1]", "ASC")
	if p.ServiceID != "" {
		q.Set("where[serviceId]", p.ServiceID)
	}
	if p.Search != "" {
		for i, key := range contactSearchKeys {
			q.Set(fmt.Sprintf("where[$or][%d][%s][$iLike]", i, key), "%"+p.Search+"%")
		}
	}
	for key, v := range map[string]*bool{"isMe": p.IsMe, "isGroup": p.IsGroup, "isBroadcast": p.IsBroadcast} {
		if v != nil {
			q.Set("where["+key+"]", strconv.FormatBool(*v))
		}
	}
	return getPage[Contact](ctx, c, "/api/v1/contacts", q, p.PageParams)
}

// GetContact returns the contact id with its service, current ticket, tags
// and custom fields (GET /api/v1/contacts/:id). The API answers a missing id
// with 200 and an empty body; GetContact reports it as found false, and leaves
// to the caller what that means.
func (c *Client) GetContact(ctx context.Context, id string) (Contact, bool, error) {
	q := url.Values{}
	q.Set("include[0]", "service")
	q.Set("include[1]", "currentTicket")
	q.Set("include[2]", "tags")
	q.Set("include[3][model]", "customFieldValues")
	q.Set("include[3][include][0]", "customField")
	q.Set("formatCustomFields", "true")
	path := "/api/v1/contacts/" + url.PathEscape(id) + "?" + q.Encode()
	raw, err := c.fetch(ctx, path)
	if err != nil {
		return Contact{}, false, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return Contact{}, false, nil
	}
	// A JSON null leaves out nil, as an empty body.
	var out *Contact
	if err := decode(path, raw, &out); err != nil || out == nil {
		return Contact{}, false, err
	}
	return *out, true, nil
}
