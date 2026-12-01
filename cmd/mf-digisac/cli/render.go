package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/paging"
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
// value on a model. Every domain field type has this shape.
type field[T any] struct {
	Name    string
	Concise bool
	Value   func(T) any
}

// fieldsOf is a domain field list as the renderer reads it. Every domain's
// field type (activity.Field, contact.Field, user.StatusField) has field's
// shape, so each entry converts directly.
func fieldsOf[T any, F ~struct {
	Name    string
	Concise bool
	Value   func(T) any
}](fs []F) []field[T] {
	out := make([]field[T], len(fs))
	for i, f := range fs {
		out[i] = field[T](f)
	}
	return out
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
	return conciseFields(all), nil
}

// conciseFields is the Concise view of all, in all's order.
func conciseFields[T any](all []field[T]) []field[T] {
	var out []field[T]
	for _, f := range all {
		if f.Concise {
			out = append(out, f)
		}
	}
	return out
}

// pickFields is the fields of all that names lists, in all's order. An
// unknown or missing name is a usage error that lists the valid ones.
func pickFields[T any](all []field[T], names []string) ([]field[T], error) {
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
	var out []field[T]
	for _, f := range all {
		if want[f.Name] {
			out = append(out, f)
		}
	}
	return out, nil
}

// addPageFlags adds the pagination flags of every list: --limit and
// --page-token.
func addPageFlags(cmd *cobra.Command, limit *int, token *string) {
	cmd.Flags().IntVar(limit, "limit", paging.DefaultLimit,
		fmt.Sprintf("Items per page, at most %d (0 means %d)", paging.MaxLimit, paging.DefaultLimit))
	cmd.Flags().StringVar(token, "page-token", "",
		"The next_page_token of the previous page; repeat that call's other flags unchanged")
}

// addWindowFlags adds --since and --until, the Time window of a list.
func addWindowFlags(cmd *cobra.Command, since, until *string) {
	cmd.Flags().StringVar(since, "since", paging.DefaultSince,
		"Start of the time window: a duration before now (30m, 24h, 7d), an RFC 3339 time, or a date (midnight UTC)")
	cmd.Flags().StringVar(until, "until", "",
		"End of the time window, in the same forms as --since (default now)")
}

// printObject prints v as one JSON object holding fields, in their order.
func printObject[T any](w io.Writer, v T, fields []field[T]) error {
	var b bytes.Buffer
	if err := writeObject(&b, v, fields); err != nil {
		return err
	}
	return writeIndented(w, b.Bytes())
}

// printPage prints page as the list envelope,
// {"items", "next_page_token", "since", "until"}, each item holding fields.
// An empty next token, and a nil since or until, print as null.
func printPage[T any](w io.Writer, page paging.Page[T], fields []field[T]) error {
	return printPageWith(w, page, func(b *bytes.Buffer, item T) error { return writeObject(b, item, fields) })
}

// printPageWith is printPage with each item written by write.
func printPageWith[T any](w io.Writer, page paging.Page[T], write func(*bytes.Buffer, T) error) error {
	var b bytes.Buffer
	b.WriteString(`{"items":[`)
	for i, item := range page.Items {
		if i > 0 {
			b.WriteByte(',')
		}
		if err := write(&b, item); err != nil {
			return err
		}
	}
	var next *string
	if page.Next != "" {
		next = &page.Next
	}
	rest, err := json.Marshal(struct {
		Next  *string    `json:"next_page_token"`
		Since *time.Time `json:"since"`
		Until *time.Time `json:"until"`
	}{next, utc(page.Since), utc(page.Until)})
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	b.WriteString("],")
	b.Write(rest[1:])
	return writeIndented(w, b.Bytes())
}

// utc is t in UTC, so it prints with Z.
func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// writeObject writes v to b as one JSON object holding fields, in their
// order.
func writeObject[T any](b *bytes.Buffer, v T, fields []field[T]) error {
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
	return nil
}

// writeIndented writes the compact JSON raw to w, indented, with a final
// newline.
func writeIndented(w io.Writer, raw []byte) error {
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	out.WriteByte('\n')
	if _, err := w.Write(out.Bytes()); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}

// joinValues lists an enum's values for a usage error or a flag's help:
// "a, b, c".
func joinValues[T ~string](values []T) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = string(v)
	}
	return strings.Join(out, ", ")
}
