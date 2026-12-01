package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/auth"
)

func newTimelineCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "timeline",
		Short: "Read every Activity of a Contact or a Ticket in time order",
		Long: `Commands for reading a Timeline: every Activity of one Contact (its
Messages, Comments and Events) in time order. A Ticket's Activities are a
slice of its Contact's Timeline.`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newTimelineListCmd())
	return cmd
}

func newTimelineListCmd() *cobra.Command {
	var p activity.ListParams
	cmd := &cobra.Command{
		Use:   useList,
		Short: "List every Activity of one Contact or one Ticket in time order",
		Long: `List the Messages, Comments and Events of exactly one Contact (--contact) or
one Ticket (--ticket) in a time window, oldest first, one page per call. Each
item is {"kind": "message"|"comment"|"event", "<kind>": {…its Concise view…}};
an Activity whose kind can't be told prints as {"kind": "unknown{<raw type>}",
"activity": {…its base…}}. There is no --detailed or --fields: read one item
in full with messages get, comments get or events get. The output is
{items, next_page_token, since, until}; since and until are the window used.
To read the next page, repeat the same call with --page-token set to
next_page_token; null means the last page.`,
		Example: `  # A Contact's conversation of the last 24 hours
  mf-digisac timeline list --contact 7f8c2b1e-0000-4000-8000-000000000001

  # One Ticket's conversation since a date
  mf-digisac timeline list --ticket 7f8c2b1e-0000-4000-8000-000000000003 --since 2026-11-01

  # The next page: the same call plus the token the last one printed
  mf-digisac timeline list --contact 7f8c2b1e-0000-4000-8000-000000000001 --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkScope(p.Contact, p.Ticket); err != nil {
				return err
			}
			// Resolved before the credentials are read, so a usage error
			// never depends on them.
			q, err := p.ResolveTimeline(time.Now())
			if err != nil {
				return fmt.Errorf("list timeline: %w", err)
			}
			return runTimelineList(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), q)
		},
	}
	addScopeFlags(cmd, &p.Contact, &p.Ticket)
	addWindowFlags(cmd, &p.Since, &p.Until)
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	return cmd
}

func runTimelineList(ctx context.Context, stdout, debug io.Writer, q activity.ListQuery) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	page, err := app.New(creds, debug).Activities.Timeline(ctx, q)
	if err != nil {
		return fmt.Errorf("list timeline: %w", err)
	}
	return printPageWith(stdout, page, writeTimelineItem)
}

// writeTimelineItem writes it as {"kind", "<kind>": {…Concise view…}}, or
// for an Activity whose kind can't be told {"kind", "activity": {…base…}}.
// The key is the item's Kind, so the kind names live only in activity.
func writeTimelineItem(b *bytes.Buffer, it activity.TimelineItem) error {
	switch it.Kind {
	case activity.KindMessage:
		return writeTimelineObject(b, it.Kind, it.Message, fieldsOf(activity.MessageFields()))
	case activity.KindComment:
		return writeTimelineObject(b, it.Kind, it.Comment, fieldsOf(activity.CommentFields()))
	case activity.KindEvent:
		return writeTimelineObject(b, it.Kind, it.Event, fieldsOf(activity.EventFields()))
	default:
		return writeTimelineObject(b, it.Kind, it.Activity, fieldsOf(activity.BaseFields()))
	}
}

// writeTimelineObject writes {"kind": kind, "<key>": {…the Concise view of
// v…}}, the key being kind, or activity for a kind that can't be told. A nil
// v is an item without the model its kind names.
func writeTimelineObject[T any](b *bytes.Buffer, kind activity.Kind, v *T, fields []field[T]) error {
	if v == nil {
		return fmt.Errorf("write timeline item: kind %s has no model", kind)
	}
	key := string(kind)
	if !kind.IsValid() {
		key = "activity"
	}
	head, err := json.Marshal(kind)
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	name, err := json.Marshal(key)
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	b.WriteString(`{"kind":`)
	b.Write(head)
	b.WriteByte(',')
	b.Write(name)
	b.WriteByte(':')
	if err := writeObject(b, *v, conciseFields(fields)); err != nil {
		return err
	}
	b.WriteByte('}')
	return nil
}
