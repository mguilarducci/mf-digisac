package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

// field is one entry of a resource's field list, as each domain package
// declares it: the JSON name, whether the Concise view holds it, and its
// value on a model.
type field[T any] struct {
	name    string
	concise bool
	value   func(T) any
}

// addViewFlags adds --detailed and --fields to a command that prints a
// resource.
func addViewFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("detailed", false, "Print every field (the Detailed view)")
	cmd.Flags().StringSlice("fields", nil, "Print only these top-level fields, in the schema's order")
}

// selectFields is the part of all that the command's --detailed and
// --fields ask for, in all's order: the Concise view by default.
func selectFields[T any](cmd *cobra.Command, all []field[T]) ([]field[T], error) {
	detailed, err := cmd.Flags().GetBool("detailed")
	if err != nil {
		return nil, fmt.Errorf("read --detailed: %w", err)
	}
	names, err := cmd.Flags().GetStringSlice("fields")
	if err != nil {
		return nil, fmt.Errorf("read --fields: %w", err)
	}
	picked := cmd.Flags().Changed("fields")
	switch {
	case picked && detailed:
		return nil, &usageError{err: errors.New("--fields and --detailed cannot be used together")}
	case detailed:
		return all, nil
	case picked:
		return pickFields(all, names)
	}
	var out []field[T]
	for _, f := range all {
		if f.concise {
			out = append(out, f)
		}
	}
	return out, nil
}

// pickFields is the fields of all that names lists, in all's order. An
// unknown or missing name is a usage error that lists the valid ones.
func pickFields[T any](all []field[T], names []string) ([]field[T], error) {
	valid := make([]string, 0, len(all))
	for _, f := range all {
		valid = append(valid, f.name)
	}
	want := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if !slices.Contains(valid, n) {
			return nil, &usageError{err: fmt.Errorf("unknown field %q for --fields; valid fields: %s", n, strings.Join(valid, ", "))}
		}
		want[n] = true
	}
	if len(want) == 0 {
		return nil, &usageError{err: fmt.Errorf("--fields needs at least one field; valid fields: %s", strings.Join(valid, ", "))}
	}
	var out []field[T]
	for _, f := range all {
		if want[f.name] {
			out = append(out, f)
		}
	}
	return out, nil
}

// printObject prints v as one JSON object holding fields, in their order.
func printObject[T any](w io.Writer, v T, fields []field[T]) error {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(f.name)
		if err != nil {
			return fmt.Errorf("write JSON: %w", err)
		}
		value, err := json.Marshal(f.value(v))
		if err != nil {
			return fmt.Errorf("write JSON field %s: %w", f.name, err)
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	var out bytes.Buffer
	if err := json.Indent(&out, b.Bytes(), "", "  "); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	out.WriteByte('\n')
	if _, err := w.Write(out.Bytes()); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}
