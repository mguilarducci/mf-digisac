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

	"github.com/mguilarducci/mf-digisac/internal/schema"
)

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

// addViewFlags adds --detailed and --fields to a command that prints a
// resource.
func addViewFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("detailed", false, "Print every field (the Detailed view)")
	cmd.Flags().StringSlice("fields", nil, "Print only these top-level fields, in the schema's order")
}

// selectFields is the part of all that the command's --detailed and
// --fields ask for, in all's order: the Concise view by default.
func selectFields[T any](cmd *cobra.Command, all []schema.Field[T]) ([]schema.Field[T], error) {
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
	var out []schema.Field[T]
	for _, f := range all {
		if f.Concise {
			out = append(out, f)
		}
	}
	return out, nil
}

// pickFields is the fields of all that names lists, in all's order. An
// unknown or missing name is a usage error that lists the valid ones.
func pickFields[T any](all []schema.Field[T], names []string) ([]schema.Field[T], error) {
	valid := make([]string, 0, len(all))
	for _, f := range all {
		valid = append(valid, f.Name)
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
	var out []schema.Field[T]
	for _, f := range all {
		if want[f.Name] {
			out = append(out, f)
		}
	}
	return out, nil
}

// printObject prints v as one JSON object holding fields, in their order.
func printObject[T any](w io.Writer, v T, fields []schema.Field[T]) error {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(f.Name)
		if err != nil {
			return fmt.Errorf("write JSON: %w", err)
		}
		value, err := json.Marshal(f.Value(v))
		if err != nil {
			return fmt.Errorf("write JSON field %s: %w", f.Name, err)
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
