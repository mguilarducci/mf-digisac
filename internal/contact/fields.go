package contact

// Field is one field of a schema T, here the Contact's: its JSON name,
// whether the Concise view holds it, and how to read it from the model. The
// Detailed view holds every field. It has the shape of every domain's field
// type, so the renderer reads them all alike.
type Field[T any] struct {
	Name    string
	Concise bool
	Value   func(T) any
}

// Fields is the Contact schema of contacts list in print order. The renderer
// walks it for the Concise view, the Detailed view and a pick of fields. It leaves out
// tags and custom fields: the list never fetches them, so printing them empty
// would claim the Contact has none.
func Fields() []Field[Contact] {
	return []Field[Contact]{
		{"id", true, func(c Contact) any { return c.ID }},
		{"name", true, func(c Contact) any { return c.Name }},
		{"internal_name", true, func(c Contact) any { return c.InternalName }},
		{"alternative_name", true, func(c Contact) any { return c.AlternativeName }},
		{"type", true, func(c Contact) any { return c.Type }},
		{"phone", true, func(c Contact) any { return c.Phone }},
		{"email", true, func(c Contact) any { return c.Email }},
		{"handle", true, func(c Contact) any { return c.Handle }},
		{"service", true, func(c Contact) any { return c.Service }},
		{"current_ticket", true, func(c Contact) any { return c.CurrentTicket }},
		{"last_message_at", true, func(c Contact) any { return c.LastMessageAt }},
		{"last_contact_message_at", true, func(c Contact) any { return c.LastContactMessageAt }},
		{"unread", true, func(c Contact) any { return c.Unread }},
		{"archived", true, func(c Contact) any { return c.Archived }},
		{"visible", true, func(c Contact) any { return c.Visible }},
		{"archived_at", false, func(c Contact) any { return c.ArchivedAt }},
		{"created_at", false, func(c Contact) any { return c.CreatedAt }},
		{"updated_at", false, func(c Contact) any { return c.UpdatedAt }},
		{"deleted_at", false, func(c Contact) any { return c.DeletedAt }},
		{"last_message", false, func(c Contact) any { return c.LastMessage }},
		{"status", false, func(c Contact) any { return c.Status }},
		{"origin", false, func(c Contact) any { return c.Origin }},
		{"saved", false, func(c Contact) any { return c.Saved }},
		{"had_chat", false, func(c Contact) any { return c.HadChat }},
		{"silenced", false, func(c Contact) any { return c.Silenced }},
		{"unsubscribed", false, func(c Contact) any { return c.Unsubscribed }},
		{"bot_running", false, func(c Contact) any { return c.BotRunning }},
		{"note", false, func(c Contact) any { return c.Note }},
		{"accepted_term_at", false, func(c Contact) any { return c.AcceptedTermAt }},
		{"hsm_expires_at", false, func(c Contact) any { return c.HSMExpiresAt }},
		{"default_user", false, func(c Contact) any { return c.DefaultUser }},
		{"default_department", false, func(c Contact) any { return c.DefaultDepartment }},
		{"person", false, func(c Contact) any { return c.Person }},
		{"block", false, func(c Contact) any { return c.Block }},
		{"info", false, func(c Contact) any { return c.Info }},
		{"whatsapp", false, func(c Contact) any { return c.WhatsApp }},
		{"group", false, func(c Contact) any { return c.Group }},
	}
}

// GetFields is the Contact schema of contacts get: Fields with tags and
// custom fields at the end of the Detailed view. A test fails when a model
// field is missing from it.
func GetFields() []Field[Contact] {
	return append(Fields(),
		Field[Contact]{"tags", false, func(c Contact) any { return c.Tags }},
		Field[Contact]{"custom_fields", false, func(c Contact) any { return c.CustomFields }},
	)
}
