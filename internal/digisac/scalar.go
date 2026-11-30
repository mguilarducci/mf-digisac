package digisac

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Scalar is a JSON string or number kept as its text, for an API code that
// may come either way: 3 and "3" both decode to "3".
type Scalar string

// UnmarshalJSON reads a string as its value and any other scalar as its
// JSON text.
func (s *Scalar) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return fmt.Errorf("decode scalar: %w", err)
		}
		*s = Scalar(v)
		return nil
	}
	*s = Scalar(bytes.TrimSpace(b))
	return nil
}
