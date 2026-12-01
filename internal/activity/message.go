package activity

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/enum"
)

// Message is what an Account and a Contact send each other: the Activity
// base plus its type, File metadata (never the signed URL), delivery state
// and per-type content. A nil pointer prints as null.
type Message struct {
	Base

	Type                  *MessageType
	File                  *File
	QuotedMessage         *IDRef
	ReactionParentMessage *IDRef
	Ack                   *Ack
	// Edited, Revoked and HasReaction are false when the API leaves their
	// key out or sends null, since it sends them only when true, and nil
	// (null) only when the key holds a value of the wrong type.
	Edited      *bool
	Revoked     *bool
	HasReaction *bool
	Location    *Location
	VCards      []string
	Mentions    []Ref

	// Reactions are the reaction Messages on this one. Only GetMessage
	// reads them; nil (null) when the API does not send them.
	Reactions []Reaction

	Obfuscated *bool
	Origin     *Origin
}

// File is the metadata of a Message's File. Its signed URL is never part of
// it.
type File struct {
	ID        string  `json:"id"`
	Name      *string `json:"name"`
	Mimetype  *string `json:"mimetype"`
	Extension *string `json:"extension"`
	Checksum  *string `json:"checksum"`
}

// IDRef is a reference whose only label is its id, such as another
// Message.
type IDRef struct {
	ID string `json:"id"`
}

// Location is a shared location.
type Location struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Reaction is one reaction to a Message: who reacted, when, with what, and
// whether it was later removed. ID is null when the API sends none, so the
// reaction still prints.
type Reaction struct {
	ID        *string    `json:"id"`
	Timestamp *time.Time `json:"timestamp"`
	Author    Author     `json:"author"`
	Text      *string    `json:"text"`
	Revoked   *bool      `json:"revoked"`
}

// MessageType is the kind of a Message, by the API's own names.
type MessageType string

// The message types.
const (
	MessageTypeChat     MessageType = "chat"
	MessageTypeAudio    MessageType = "audio"
	MessageTypePTT      MessageType = "ptt"
	MessageTypeVideo    MessageType = "video"
	MessageTypeImage    MessageType = "image"
	MessageTypeDocument MessageType = "document"
	MessageTypeVCard    MessageType = "vcard"
	MessageTypeLocation MessageType = "location"
	MessageTypeEmail    MessageType = "email"
	MessageTypeSticker  MessageType = "sticker"
	MessageTypeReaction MessageType = "reaction"
	MessageTypeHSM      MessageType = "hsm"
)

// ValidMessageTypes lists every MessageType.
func ValidMessageTypes() []MessageType {
	return []MessageType{
		MessageTypeChat, MessageTypeAudio, MessageTypePTT, MessageTypeVideo, MessageTypeImage, MessageTypeDocument,
		MessageTypeVCard, MessageTypeLocation, MessageTypeEmail, MessageTypeSticker, MessageTypeReaction, MessageTypeHSM,
	}
}

// IsValid reports whether t is a known MessageType.
func (t MessageType) IsValid() bool { return slices.Contains(ValidMessageTypes(), t) }

// messageTypes maps the API's type to ours: the same names.
var messageTypes = func() map[string]MessageType {
	m := map[string]MessageType{}
	for _, t := range ValidMessageTypes() {
		m[string(t)] = t
	}
	return m
}()

// Ack is a Message's delivery state.
type Ack string

// The delivery states.
const (
	AckError   Ack = "error"
	AckPending Ack = "pending"
	AckServer  Ack = "server"
	AckDevice  Ack = "device"
	AckRead    Ack = "read"
	AckPlayed  Ack = "played"
)

// ValidAcks lists every Ack.
func ValidAcks() []Ack {
	return []Ack{AckError, AckPending, AckServer, AckDevice, AckRead, AckPlayed}
}

// IsValid reports whether a is a known Ack.
func (a Ack) IsValid() bool { return slices.Contains(ValidAcks(), a) }

// acks maps the API's data.ack, WhatsApp's numeric scale (or "error"), to
// ours.
var acks = map[string]Ack{
	"-1": AckError, "error": AckError, "0": AckPending, "1": AckServer, "2": AckDevice, "3": AckRead, "4": AckPlayed,
}

// Origin is who produced a Message on the Account's side: a User or a bot.
// It is null for a Message received, or sent from the phone.
type Origin string

// The origins.
const (
	OriginUser Origin = "user"
	OriginBot  Origin = "bot"
)

// ValidOrigins lists every Origin.
func ValidOrigins() []Origin { return []Origin{OriginUser, OriginBot} }

// IsValid reports whether o is a known Origin.
func (o Origin) IsValid() bool { return slices.Contains(ValidOrigins(), o) }

var origins = map[string]Origin{"user": OriginUser, "bot": OriginBot}

func (s *service) GetMessage(ctx context.Context, id string) (Message, error) {
	w, found, err := s.src.GetMessageWithReactions(ctx, id)
	if err != nil {
		return Message{}, fmt.Errorf("get message %s: read record: %w", id, err)
	}
	if !found {
		return Message{}, fmt.Errorf("get message %s: %w: the API answered with no record", id, digisac.ErrNotFound)
	}
	if !isMessage(w) {
		return Message{}, fmt.Errorf("get message %s: %w: the record is not a message", id, digisac.ErrNotFound)
	}
	m, err := s.messageFromWire(w)
	if err != nil {
		return Message{}, fmt.Errorf("get message %s: %w", id, err)
	}
	if rs, ok := w.Reactions.Get(); ok {
		m.Reactions = reactionsFromWire(rs)
	}
	return m, nil
}

// isMessage tells a Message record by the rule of the messages list's
// where, NULLs included, so get and list agree: isComment set to false, and
// a type that is set and is neither comment nor an Event's. A type the CLI
// does not know is a Message; a record with a NULL in either is none.
func isMessage(w digisac.Message) bool {
	return isFalse(w.IsComment) && hasType(w) && w.Type.Value() != digisac.TypeComment && !isEvent(w)
}

// messageFromWire turns the wire record into a Message. Only the id and
// the timestamp are required; any other key that is absent, null or
// malformed becomes null, or an empty list.
func (s *service) messageFromWire(w digisac.Message) (Message, error) {
	b, err := baseFromWire(w, messageAuthor(w))
	if err != nil {
		return Message{}, err
	}
	data := w.Data.Value()
	return Message{
		Base:                  b,
		Type:                  messageTypeFromWire(w.Type),
		File:                  fileFromWire(w.File),
		QuotedMessage:         idRef(w.QuotedMessageID, messageRef),
		ReactionParentMessage: idRef(w.ReactionParentMessageID, messageRef),
		Ack:                   ackFromWire(data.Ack),
		Edited:                flagFromWire(data.Edited),
		Revoked:               flagFromWire(data.SoftRevoked),
		HasReaction:           flagFromWire(data.HasReaction),
		Location:              locationFromWire(data.Location),
		VCards:                vcardsFromWire(data.VCard),
		Mentions:              mentionsFromWire(w.MentionedList),
		Obfuscated:            w.Obfuscated.Ptr(),
		Origin:                enum.FromWirePtr(w.Origin.Get, origins),
	}, nil
}

// messageAuthor is who wrote the Message, by the rule of the author
// filters' where, NULLs included, so each filter keeps exactly the Messages
// of its kind: a bot when isFromBot is true; else, with isFromBot false, a
// User when isFromMe is true and the Contact (in a group, the member) when
// it is false. A record that leaves either NULL matches no filter, so its
// author is unknown{}, with no id or name.
func messageAuthor(w digisac.Message) Author {
	switch {
	case w.IsFromBot.Value():
		return Author{Kind: AuthorKindBot}
	case !isFalse(w.IsFromBot):
		return Author{Kind: enum.FromWire[AuthorKind]("", nil)}
	case w.IsFromMe.Value():
		return Author{Kind: AuthorKindUser, ID: w.UserID.Ptr(), Name: userName(w)}
	case isFalse(w.IsFromMe):
		var name *string
		if _, ok := w.FromID.Get(); ok {
			name = w.From.Value().Name.Ptr()
		}
		return Author{Kind: AuthorKindContact, ID: w.FromID.Ptr(), Name: name}
	default:
		return Author{Kind: enum.FromWire[AuthorKind]("", nil)}
	}
}

// messageTypeFromWire is the Message's type: nil when the API leaves it
// out or sends null, else unknown{<raw>} for a value the CLI does not know,
// including one of the wrong JSON type, printed as the API sent it.
func messageTypeFromWire(t digisac.Opt[string]) *MessageType {
	if raw, ok := t.MalformedText(); ok {
		v := enum.FromWire(raw, messageTypes)
		return &v
	}
	return enum.FromWirePtr(t.Get, messageTypes)
}

// flagFromWire is a data flag the API sends only when true: false when its
// key is absent or null, nil when it holds a value of the wrong type.
func flagFromWire(f digisac.Opt[bool]) *bool {
	if f.Malformed() {
		return nil
	}
	v := f.Value()
	return &v
}

func ackFromWire(raw digisac.Opt[digisac.Scalar]) *Ack {
	v, ok := raw.Get()
	if !ok {
		return nil
	}
	a := enum.FromWire(string(v), acks)
	return &a
}

func fileFromWire(f digisac.Opt[digisac.IncludedFile]) *File {
	w, ok := f.Get()
	if !ok {
		return nil
	}
	id, ok := w.ID.Get()
	if !ok {
		return nil
	}
	return &File{ID: id, Name: w.Name.Ptr(), Mimetype: w.Mimetype.Ptr(), Extension: w.Extension.Ptr(), Checksum: w.Checksum.Ptr()}
}

// messageRef is a reference to another Message, labelled by its id alone.
func messageRef(id string) IDRef { return IDRef{ID: id} }

// locationFromWire is the location, or nil unless both its lat and lng are
// numbers.
func locationFromWire(l digisac.Opt[digisac.MessageLocation]) *Location {
	w := l.Value()
	lat, okLat := w.Lat.Get()
	lng, okLng := w.Lng.Get()
	if !okLat || !okLng {
		return nil
	}
	return &Location{Lat: lat, Lng: lng}
}

func vcardsFromWire(v digisac.Opt[digisac.VCards]) []string {
	out := []string{}
	return append(out, v.Value()...)
}

// mentionsFromWire is the mentioned Contacts; one without a usable id is
// skipped.
func mentionsFromWire(list digisac.Opt[[]digisac.Opt[digisac.IncludedContact]]) []Ref {
	out := []Ref{}
	for _, item := range list.Value() {
		c := item.Value()
		if id, ok := c.ID.Get(); ok {
			out = append(out, Ref{ID: id, Name: c.Name.Ptr()})
		}
	}
	return out
}

// reactionsFromWire is the reactions to a Message; one without a usable id
// prints with its id null, and only a null entry is skipped.
func reactionsFromWire(list []digisac.Opt[digisac.Message]) []Reaction {
	out := []Reaction{}
	for _, item := range list {
		w, ok := item.Get()
		if !ok {
			continue
		}
		out = append(out, Reaction{
			ID: w.ID.Ptr(), Timestamp: w.Timestamp.Ptr(), Author: messageAuthor(w), Text: w.Text.Ptr(),
			Revoked: w.IsRevokedReaction.Ptr(),
		})
	}
	return out
}
