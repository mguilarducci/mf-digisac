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

func newMessagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "messages",
		Short: "Read the Messages of a Contact or a Ticket",
		Long: `Commands for reading Messages: what an Account and a Contact send each
other (texts, media, reactions), written by the Contact, a User or a bot.`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newMessagesListCmd(), newMessagesGetCmd())
	return cmd
}

func newMessagesListCmd() *cobra.Command {
	var p activity.MessageListParams
	var author string
	cmd := &cobra.Command{
		Use:   useList,
		Short: "List the Messages of one Contact or one Ticket",
		Long: `List the Messages of exactly one Contact (--contact) or one Ticket
(--ticket) in a time window, oldest first, one page per call. --author keeps
only what the Contact, a User or a bot wrote. A reaction is a Message of type
reaction. The output is {items, next_page_token, since, until}; since and
until are the window used. To read the next page, repeat the same call with
--page-token set to next_page_token; null means the last page.`,
		Example: `  # A Contact's Messages of the last 24 hours
  digisac messages list --contact 7f8c2b1e-0000-4000-8000-000000000001

  # Only what the Contact sent in one Ticket, since a date
  digisac messages list --ticket 7f8c2b1e-0000-4000-8000-000000000003 --author contact --since 2026-11-01

  # The next page: the same call plus the token the last one printed
  digisac messages list --contact 7f8c2b1e-0000-4000-8000-000000000001 --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkScope(p.Contact, p.Ticket); err != nil {
				return err
			}
			if author != "" {
				p.Author = activity.AuthorFilter(author)
				if !p.Author.IsValid() {
					return &usageError{err: fmt.Errorf("invalid --author %q; valid authors: %s", author, joinValues(activity.ValidAuthorFilters()))}
				}
			}
			fields, err := selectFields(cmd, messageFields())
			if err != nil {
				return err
			}
			// Resolved before the credentials are read, so a usage error
			// never depends on them.
			q, err := p.Resolve(time.Now())
			if err != nil {
				return fmt.Errorf("list messages: %w", err)
			}
			return runMessagesList(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), q, fields)
		},
	}
	addScopeFlags(cmd, &p.Contact, &p.Ticket)
	cmd.Flags().StringVar(&author, "author", "",
		"Only the Messages this `author` wrote: "+joinValues(activity.ValidAuthorFilters())+" (default all)")
	addWindowFlags(cmd, &p.Since, &p.Until)
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	addViewFlags(cmd)
	return cmd
}

func runMessagesList(ctx context.Context, stdout, debug io.Writer, q activity.ListQuery, fields []field[activity.Message]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	page, err := app.New(creds, debug).Activities.ListMessages(ctx, q)
	if err != nil {
		return fmt.Errorf("list messages: %w", err)
	}
	return printPage(stdout, page, fields)
}

func newMessagesGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   useGet,
		Short: "Print one Message with its reactions",
		Long: `Print the Message with this id, with who reacted to it. An id of a
Comment or an Event is not_found. The Concise view is the default; --detailed
adds every field, and --fields picks some.`,
		Example: `  # The Concise view, with the reactions
  digisac messages get 7f8c2b1e-0000-4000-8000-000000000005

  # Every field
  digisac messages get 7f8c2b1e-0000-4000-8000-000000000005 --detailed`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, messageGetFields())
			if err != nil {
				return err
			}
			return runMessagesGet(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), args[0], fields)
		},
	}
	addViewFlags(cmd)
	return cmd
}

func runMessagesGet(ctx context.Context, stdout, debug io.Writer, id string, fields []field[activity.Message]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	m, err := app.New(creds, debug).Activities.GetMessage(ctx, id)
	if err != nil {
		return fmt.Errorf("read message: %w", err)
	}
	return printObject(stdout, m, fields)
}

// messageFields is the domain's field list of messages list, as the
// renderer reads it.
func messageFields() []field[activity.Message] {
	return activityFields(activity.MessageFields())
}

// messageGetFields is the domain's field list of messages get, as the
// renderer reads it.
func messageGetFields() []field[activity.Message] {
	return activityFields(activity.MessageGetFields())
}
