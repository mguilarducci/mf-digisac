package digisac

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
)

// Contact is a contact as GET /contacts and GET /contacts/:id return it,
// with the keys the CLI reads. A key the API may send as null is a pointer.
type Contact struct {
	ID                   string            `json:"id"`
	IDFromService        *string           `json:"idFromService"`
	Name                 *string           `json:"name"`
	InternalName         *string           `json:"internalName"`
	AlternativeName      *string           `json:"alternativeName"`
	IsGroup              bool              `json:"isGroup"`
	IsBroadcast          bool              `json:"isBroadcast"`
	IsMe                 bool              `json:"isMe"`
	IsMyContact          bool              `json:"isMyContact"`
	HadChat              bool              `json:"hadChat"`
	Visible              bool              `json:"visible"`
	Status               *string           `json:"status"`
	IsSilenced           bool              `json:"isSilenced"`
	Data                 ContactData       `json:"data"`
	Note                 *string           `json:"note"`
	Unread               int               `json:"unread"`
	LastMessageAt        *string           `json:"lastMessageAt"`
	Unsubscribed         bool              `json:"unsubscribed"`
	LastContactMessageAt *string           `json:"lastContactMessageAt"`
	AcceptedTermAt       *string           `json:"acceptedTermAt"`
	HSMExpirationTime    *string           `json:"hsmExpirationTime"`
	Block                *bool             `json:"block"`
	DataBlock            *ContactDataBlock `json:"dataBlock"`
	Origin               *string           `json:"origin"`
	ArchivedAt           *string           `json:"archivedAt"`
	ServiceID            string            `json:"serviceId"`
	DefaultDepartmentID  *string           `json:"defaultDepartmentId"`
	DefaultUserID        *string           `json:"defaultUserId"`
	CurrentTicketID      *string           `json:"currentTicketId"`
	LastMessageID        *string           `json:"lastMessageId"`
	PersonID             *string           `json:"personId"`
	CreatedAt            *string           `json:"createdAt"`
	UpdatedAt            *string           `json:"updatedAt"`
	DeletedAt            *string           `json:"deletedAt"`

	// Relations, present only when the query includes them.
	Service       *Service               `json:"service"`
	CurrentTicket *Ticket                `json:"currentTicket"`
	Tags          []Tag                  `json:"tags"`
	CustomFields  map[string]CustomField `json:"customFields"`
}

// ContactData is the data object of a Contact.
type ContactData struct {
	Number        *string            `json:"number"`
	Email         *string            `json:"email"`
	BotIsRunning  bool               `json:"botIsRunning"`
	LIDID         *string            `json:"lidId"`
	JIDID         *string            `json:"jidId"`
	ValidNumber   *string            `json:"validNumber"`
	Valid         *bool              `json:"valid"`
	Info          *ContactInfo       `json:"info"`
	GroupSyncedAt *string            `json:"groupSyncedAt"`
	GroupSettings *ContactGroupSetup `json:"groupSettings"`
}

// ContactInfo is the personal info a User filled in for a Contact.
type ContactInfo struct {
	Birthday     *string `json:"birthday"`
	CPF          *string `json:"cpf"`
	RG           *string `json:"rg"`
	Gender       *string `json:"gender"`
	Email        *string `json:"email"`
	PhoneNumbers *string `json:"phoneNumbers"`
	City         *string `json:"city"`
	State        *string `json:"state"`
	Company      *string `json:"company"`
}

// ContactGroupSetup is the settings of a group Contact.
type ContactGroupSetup struct {
	InviteURL                  *string `json:"inviteUrl"`
	OnlyAdminCanSend           *bool   `json:"onlyAdminCanSend"`
	OnlyAdminCanEditProperties *bool   `json:"onlyAdminCanEditProperties"`
	OnlyAdminCanAddMembers     *bool   `json:"onlyAdminCanAddMembers"`
	OnlyAdminCanApproveMembers *bool   `json:"onlyAdminCanApproveMembers"`
	Description                *string `json:"description"`
}

// ContactDataBlock is how and by whom a Contact was blocked. Level is the
// API's numeric code.
type ContactDataBlock struct {
	Level       *Scalar `json:"level"`
	ByUserID    *string `json:"byUserId"`
	Date        *string `json:"date"`
	Description *string `json:"description"`
}

// Service is the included service of a record.
type Service struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

// Ticket is the included ticket of a record.
type Ticket struct {
	ID       string  `json:"id"`
	Protocol *string `json:"protocol"`
}

// Tag is an included tag. The API names it by its label.
type Tag struct {
	ID    string  `json:"id"`
	Label *string `json:"label"`
}

// CustomField is one custom field of a Contact as formatCustomFields
// answers it. Value is the field's JSON value as the API sent it.
type CustomField struct {
	Name  string          `json:"name"`
	Type  *string         `json:"type"`
	Value json.RawMessage `json:"value"`
}

// ListContacts returns one page of contacts (GET /api/v1/contacts).
func (c *Client) ListContacts(ctx context.Context, p PageParams) ([]Contact, error) {
	return getPage[Contact](ctx, c, "/api/v1/contacts", url.Values{}, p)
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
