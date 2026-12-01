package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/paging"
)

func newCommentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comments",
		Short: "Read the internal Comments of a Contact or a Ticket",
		Long: `Commands for reading Comments: the internal notes Users write on a
Contact's Timeline, which the Contact never sees.`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newCommentsListCmd(), newCommentsGetCmd())
	return cmd
}

func newCommentsListCmd() *cobra.Command {
	var p activity.ListParams
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the Comments of one Contact or one Ticket",
		Long: `List the Comments of exactly one Contact (--contact) or one Ticket
(--ticket) in a time window, oldest first, one page per call. The output is
{items, next_page_token, since, until}; since and until are the window used.
To read the next page, repeat the same call with --page-token set to
next_page_token; null means the last page.`,
		Example: `  # A Contact's Comments of the last 24 hours
  mf-digisac comments list --contact 7f8c2b1e-0000-4000-8000-000000000001

  # A Ticket's Comments since a date
  mf-digisac comments list --ticket 7f8c2b1e-0000-4000-8000-000000000003 --since 2026-11-01

  # The next page: the same call plus the token the last one printed
  mf-digisac comments list --contact 7f8c2b1e-0000-4000-8000-000000000001 --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkScope(cmd, p.Contact, p.Ticket); err != nil {
				return err
			}
			fields, err := selectFields(cmd, activity.CommentFields())
			if err != nil {
				return err
			}
			q, err := p.ResolveComments(time.Now())
			if err != nil {
				return fmt.Errorf("list comments: %w", err)
			}
			return runWithApp(cmd, func(ctx context.Context, a app.App) (paging.Page[activity.Comment], error) {
				return a.Activities.ListComments(ctx, q)
			}, pageOf(fields))
		},
	}
	addScopeFlags(cmd, &p.Contact, &p.Ticket)
	addWindowFlags(cmd, &p.Since, &p.Until)
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	addViewFlags(cmd)
	return cmd
}

func newCommentsGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Print one Comment",
		Long: `Print the Comment with this id. An id of a Message or an Event is
not_found. The Concise view is the default; --detailed adds every field, and
--fields picks some.`,
		Example: `  # The Concise view
  mf-digisac comments get 7f8c2b1e-0000-4000-8000-000000000004

  # Every field
  mf-digisac comments get 7f8c2b1e-0000-4000-8000-000000000004 --detailed`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, activity.CommentFields())
			if err != nil {
				return err
			}
			return runWithApp(cmd, func(ctx context.Context, a app.App) (activity.Comment, error) {
				return a.Activities.GetComment(ctx, args[0])
			}, objectOf(fields))
		},
	}
	addViewFlags(cmd)
	return cmd
}

// addScopeFlags adds --contact and --ticket, of which an Activity list takes
// exactly one (checkScope).
func addScopeFlags(cmd *cobra.Command, contact, ticket *string) {
	cmd.Flags().StringVar(contact, "contact", "", "The Contact `id` to list for (exactly one of --contact or --ticket)")
	cmd.Flags().StringVar(ticket, "ticket", "", "The Ticket `id` to list for (exactly one of --contact or --ticket)")
}

// checkScope is the grammar of --contact and --ticket: exactly one, given
// with a non-empty id. Which flags were given decides, not their values, so
// --ticket= beside --contact is still two scopes (ADR 0004). It is checked
// here, not with cobra's MarkFlagsMutuallyExclusive and
// MarkFlagsOneRequired, whose errors are not flag errors, as gh checks flag
// groups with cmdutil.FlagErrorf.
func checkScope(cmd *cobra.Command, contact, ticket string) error {
	hasContact, hasTicket := cmd.Flags().Changed("contact"), cmd.Flags().Changed("ticket")
	switch {
	case hasContact && hasTicket:
		return &usageError{err: errors.New("--contact and --ticket cannot be used together; pass exactly one")}
	case !hasContact && !hasTicket:
		return &usageError{err: errors.New("exactly one of --contact or --ticket is required")}
	case hasContact && contact == "":
		return &usageError{err: errors.New("--contact must not be empty")}
	case hasTicket && ticket == "":
		return &usageError{err: errors.New("--ticket must not be empty")}
	}
	return nil
}
