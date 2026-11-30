// Package enum holds the one conversion from an API's raw enum value to a
// closed enum of ours. A raw value the table does not know becomes
// unknown{<raw>} (ADR 0002), so that rule lives in one place.
package enum

// FromWire returns the value table maps raw to, else unknown{<raw>}, with
// raw as text and no escaping: a numeric code prints as unknown{7}.
func FromWire[T ~string](raw string, table map[string]T) T {
	if v, ok := table[raw]; ok {
		return v
	}
	return T("unknown{" + raw + "}")
}
