package contact

import "github.com/mguilarducci/mf-digisac/internal/schema"

// Fields is the Contact schema of contacts list in print order. The renderer
// walks it for the Concise view, the Detailed view and a pick of fields. It leaves out
// tags and custom fields: the list never fetches them, so printing them empty
// would claim the Contact has none.
func Fields() []schema.Field[Contact] {
	return []schema.Field[Contact]{
		schema.Concise("id", func(c Contact) any { return c.ID }),
		schema.Concise("name", func(c Contact) any { return c.Name }),
		schema.Concise("internal_name", func(c Contact) any { return c.InternalName }),
		schema.Concise("alternative_name", func(c Contact) any { return c.AlternativeName }),
		schema.Concise("type", func(c Contact) any { return c.Type }),
		schema.Concise("phone", func(c Contact) any { return c.Phone }),
		schema.Concise("email", func(c Contact) any { return c.Email }),
		schema.Concise("handle", func(c Contact) any { return c.Handle }),
		schema.Concise("service", func(c Contact) any { return c.Service }),
		schema.Concise("current_ticket", func(c Contact) any { return c.CurrentTicket }),
		schema.Concise("last_message_at", func(c Contact) any { return c.LastMessageAt }),
		schema.Concise("last_contact_message_at", func(c Contact) any { return c.LastContactMessageAt }),
		schema.Concise("unread", func(c Contact) any { return c.Unread }),
		schema.Concise("archived", func(c Contact) any { return c.Archived }),
		schema.Concise("visible", func(c Contact) any { return c.Visible }),
		schema.Detailed("archived_at", func(c Contact) any { return c.ArchivedAt }),
		schema.Detailed("created_at", func(c Contact) any { return c.CreatedAt }),
		schema.Detailed("updated_at", func(c Contact) any { return c.UpdatedAt }),
		schema.Detailed("deleted_at", func(c Contact) any { return c.DeletedAt }),
		schema.Detailed("last_message", func(c Contact) any { return c.LastMessage }),
		schema.Detailed("status", func(c Contact) any { return c.Status }),
		schema.Detailed("origin", func(c Contact) any { return c.Origin }),
		schema.Detailed("saved", func(c Contact) any { return c.Saved }),
		schema.Detailed("had_chat", func(c Contact) any { return c.HadChat }),
		schema.Detailed("silenced", func(c Contact) any { return c.Silenced }),
		schema.Detailed("unsubscribed", func(c Contact) any { return c.Unsubscribed }),
		schema.Detailed("bot_running", func(c Contact) any { return c.BotRunning }),
		schema.Detailed("note", func(c Contact) any { return c.Note }),
		schema.Detailed("accepted_term_at", func(c Contact) any { return c.AcceptedTermAt }),
		schema.Detailed("hsm_expires_at", func(c Contact) any { return c.HSMExpiresAt }),
		schema.Detailed("default_user", func(c Contact) any { return c.DefaultUser }),
		schema.Detailed("default_department", func(c Contact) any { return c.DefaultDepartment }),
		schema.Detailed("person", func(c Contact) any { return c.Person }),
		schema.Detailed("block", func(c Contact) any { return c.Block }),
		schema.Detailed("info", func(c Contact) any { return c.Info }),
		schema.Detailed("whatsapp", func(c Contact) any { return c.WhatsApp }),
		schema.Detailed("group", func(c Contact) any { return c.Group }),
	}
}

// GetFields is the Contact schema of contacts get: Fields with tags and
// custom fields at the end of the Detailed view. A test fails when a model
// field is missing from it.
func GetFields() []schema.Field[Contact] {
	return append(Fields(),
		schema.Detailed("tags", func(c Contact) any { return c.Tags }),
		schema.Detailed("custom_fields", func(c Contact) any { return c.CustomFields }),
	)
}
