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
