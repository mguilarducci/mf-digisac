package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/paging"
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
  mf-digisac messages list --contact 7f8c2b1e-0000-4000-8000-000000000001

  # Only what the Contact sent in one Ticket, since a date
  mf-digisac messages list --ticket 7f8c2b1e-0000-4000-8000-000000000003 --author contact --since 2026-11-01

  # The next page: the same call plus the token the last one printed
  mf-digisac messages list --contact 7f8c2b1e-0000-4000-8000-000000000001 --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkScope(cmd, p.Contact, p.Ticket); err != nil {
				return err
			}
			if author != "" {
				p.Author = activity.AuthorFilter(author)
				if !p.Author.IsValid() {
					return &usageError{err: fmt.Errorf("invalid --author %q; valid authors: %s", author, joinValues(activity.ValidAuthorFilters()))}
				}
			}
			fields, err := selectFields(cmd, activity.MessageFields())
			if err != nil {
				return err
			}
			q, err := p.Resolve(time.Now())
			if err != nil {
				return fmt.Errorf("list messages: %w", err)
			}
			return runWithApp(cmd, func(ctx context.Context, a app.App) (paging.Page[activity.Message], error) {
				return a.Activities.ListMessages(ctx, q)
			}, pageOf(fields))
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

func newMessagesGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   useGet,
		Short: "Print one Message with its reactions",
		Long: `Print the Message with this id, with who reacted to it. An id of a
Comment or an Event is not_found. The Concise view is the default; --detailed
adds every field, and --fields picks some.`,
		Example: `  # The Concise view, with the reactions
  mf-digisac messages get 7f8c2b1e-0000-4000-8000-000000000005

  # Every field
  mf-digisac messages get 7f8c2b1e-0000-4000-8000-000000000005 --detailed`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, activity.MessageGetFields())
			if err != nil {
				return err
			}
			return runWithApp(cmd, func(ctx context.Context, a app.App) (activity.Message, error) {
				return a.Activities.GetMessage(ctx, args[0])
			}, objectOf(fields))
		},
	}
	addViewFlags(cmd)
	return cmd
}
