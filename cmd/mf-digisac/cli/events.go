package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/auth"
)

func newEventsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "events",
		Short: "Read the Events of a Contact or a Ticket",
		Long: `Commands for reading Events: what Digisac writes when a Ticket opens, moves
or closes, a ticket summary or a bot step. The Contact never sees them.`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newEventsListCmd(), newEventsGetCmd())
	return cmd
}

func newEventsListCmd() *cobra.Command {
	var p activity.ListParams
	cmd := &cobra.Command{
		Use:   useList,
		Short: "List the Events of one Contact or one Ticket",
		Long: `List the Events of exactly one Contact (--contact) or one Ticket (--ticket)
in a time window, oldest first, one page per call. Each Event has a type
(ticket_open, ticket_transfer, ticket_close, summary, bot_action) and, for a
Ticket's move, an assignment from and to a User and a Department. The output
is {items, next_page_token, since, until}; since and until are the window
used. To read the next page, repeat the same call with --page-token set to
next_page_token; null means the last page.`,
		Example: `  # How a Ticket moved through Users and Departments
  digisac events list --ticket 7f8c2b1e-0000-4000-8000-000000000003 --since 2026-11-01

  # A Contact's Events of the last 7 days
  digisac events list --contact 7f8c2b1e-0000-4000-8000-000000000001 --since 7d

  # The next page: the same call plus the token the last one printed
  digisac events list --contact 7f8c2b1e-0000-4000-8000-000000000001 --since 7d --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkScope(p.Contact, p.Ticket); err != nil {
				return err
			}
			fields, err := selectFields(cmd, eventFields())
			if err != nil {
				return err
			}
			// Resolved before the credentials are read, so a usage error
			// never depends on them.
			q, err := p.ResolveEvents(time.Now())
			if err != nil {
				return fmt.Errorf("list events: %w", err)
			}
			return runEventsList(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), q, fields)
		},
	}
	addScopeFlags(cmd, &p.Contact, &p.Ticket)
	addWindowFlags(cmd, &p.Since, &p.Until)
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	addViewFlags(cmd)
	return cmd
}

func runEventsList(ctx context.Context, stdout, debug io.Writer, q activity.ListQuery, fields []field[activity.Event]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	page, err := app.New(creds, debug).Activities.ListEvents(ctx, q)
	if err != nil {
		return fmt.Errorf("list events: %w", err)
	}
	return printPage(stdout, page, fields)
}

func newEventsGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   useGet,
		Short: "Print one Event",
		Long: `Print the Event with this id. An id of a Message or a Comment is
not_found. The Concise view is the default; --detailed adds every field, and
--fields picks some.`,
		Example: `  # The Concise view
  digisac events get 7f8c2b1e-0000-4000-8000-000000000005

  # Every field
  digisac events get 7f8c2b1e-0000-4000-8000-000000000005 --detailed`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, eventFields())
			if err != nil {
				return err
			}
			return runEventsGet(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), args[0], fields)
		},
	}
	addViewFlags(cmd)
	return cmd
}

func runEventsGet(ctx context.Context, stdout, debug io.Writer, id string, fields []field[activity.Event]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	e, err := app.New(creds, debug).Activities.GetEvent(ctx, id)
	if err != nil {
		return fmt.Errorf("read event: %w", err)
	}
	return printObject(stdout, e, fields)
}

// eventFields is the domain's field list, as the renderer reads it.
func eventFields() []field[activity.Event] {
	return activityFields(activity.EventFields())
}
