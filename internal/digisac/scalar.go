package digisac

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Scalar is a JSON string or number kept as its text, for an API code that
// may come either way: 3 and "3" both decode to "3". Any other JSON value
// fails to decode, so an Opt[Scalar] stays unset for it.
type Scalar string

// UnmarshalJSON reads a string as its value and a number as its JSON text.
func (s *Scalar) UnmarshalJSON(b []byte) error {
	var v any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf("decode scalar: %w", err)
	}
	switch v := v.(type) {
	case string:
		*s = Scalar(v)
	case json.Number:
		*s = Scalar(v.String())
	default:
		return errors.New("decode scalar: not a string or a number")
	}
	return nil
}

// VCards is the vcard data of a message, which the API sends as one string,
// a list of strings or a list of {vcard} objects. A null item, or an item of
// any other shape, is skipped, and a value of any other shape fails to
// decode, so an Opt[VCards] stays unset for it.
type VCards []string

// UnmarshalJSON reads each shape the API sends.
func (v *VCards) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*v = VCards{one}
		return nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(b, &items); err != nil {
		return fmt.Errorf("decode vcard: %w", err)
	}
	out := VCards{}
	for _, item := range items {
		var s *string
		var obj struct {
			VCard *string `json:"vcard"`
		}
		switch {
		case json.Unmarshal(item, &s) == nil:
			if s != nil {
				out = append(out, *s)
			}
		case json.Unmarshal(item, &obj) == nil && obj.VCard != nil:
			out = append(out, *obj.VCard)
		}
	}
	*v = out
	return nil
}
