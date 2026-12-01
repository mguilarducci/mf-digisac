package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/auth"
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
		Use:   useList,
		Short: "List the Comments of one Contact or one Ticket",
		Long: `List the Comments of exactly one Contact (--contact) or one Ticket
(--ticket) in a time window, oldest first, one page per call. The output is
{items, next_page_token, since, until}; since and until are the window used.
To read the next page, repeat the same call with --page-token set to
next_page_token; null means the last page.`,
		Example: `  # A Contact's Comments of the last 24 hours
  digisac comments list --contact 7f8c2b1e-0000-4000-8000-000000000001

  # A Ticket's Comments since a date
  digisac comments list --ticket 7f8c2b1e-0000-4000-8000-000000000003 --since 2026-11-01

  # The next page: the same call plus the token the last one printed
  digisac comments list --contact 7f8c2b1e-0000-4000-8000-000000000001 --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := checkScope(p.Contact, p.Ticket); err != nil {
				return err
			}
			fields, err := selectFields(cmd, commentFields())
			if err != nil {
				return err
			}
			// Resolved before the credentials are read, so a usage error
			// never depends on them.
			q, err := p.ResolveComments(time.Now())
			if err != nil {
				return fmt.Errorf("list comments: %w", err)
			}
			return runCommentsList(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), q, fields)
		},
	}
	addScopeFlags(cmd, &p.Contact, &p.Ticket)
	addWindowFlags(cmd, &p.Since, &p.Until)
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	addViewFlags(cmd)
	return cmd
}

func runCommentsList(ctx context.Context, stdout, debug io.Writer, q activity.ListQuery, fields []field[activity.Comment]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	page, err := app.New(creds, debug).Activities.ListComments(ctx, q)
	if err != nil {
		return fmt.Errorf("list comments: %w", err)
	}
	return printPage(stdout, page, fields)
}

func newCommentsGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   useGet,
		Short: "Print one Comment",
		Long: `Print the Comment with this id. An id of a Message or an Event is
not_found. The Concise view is the default; --detailed adds every field, and
--fields picks some.`,
		Example: `  # The Concise view
  digisac comments get 7f8c2b1e-0000-4000-8000-000000000004

  # Every field
  digisac comments get 7f8c2b1e-0000-4000-8000-000000000004 --detailed`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, commentFields())
			if err != nil {
				return err
			}
			return runCommentsGet(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), args[0], fields)
		},
	}
	addViewFlags(cmd)
	return cmd
}

func runCommentsGet(ctx context.Context, stdout, debug io.Writer, id string, fields []field[activity.Comment]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	c, err := app.New(creds, debug).Activities.GetComment(ctx, id)
	if err != nil {
		return fmt.Errorf("read comment: %w", err)
	}
	return printObject(stdout, c, fields)
}

// commentFields is the domain's field list, as the renderer reads it.
func commentFields() []field[activity.Comment] {
	return activityFields(activity.CommentFields())
}

// activityFields turns an Activity field list into the renderer's.
func activityFields[T any](fs []activity.Field[T]) []field[T] {
	out := make([]field[T], 0, len(fs))
	for _, f := range fs {
		out = append(out, field[T]{name: f.Name, concise: f.Concise, value: f.Value})
	}
	return out
}

// addScopeFlags adds --contact and --ticket, of which an Activity list takes
// exactly one (checkScope).
func addScopeFlags(cmd *cobra.Command, contact, ticket *string) {
	cmd.Flags().StringVar(contact, "contact", "", "The Contact `id` to list for (exactly one of --contact or --ticket)")
	cmd.Flags().StringVar(ticket, "ticket", "", "The Ticket `id` to list for (exactly one of --contact or --ticket)")
}

// checkScope is the grammar of --contact and --ticket: exactly one. It is
// checked here, not with cobra's MarkFlagsMutuallyExclusive and
// MarkFlagsOneRequired, whose errors are not flag errors, as gh checks flag
// groups with cmdutil.FlagErrorf.
func checkScope(contact, ticket string) error {
	switch {
	case contact != "" && ticket != "":
		return &usageError{err: errors.New("--contact and --ticket cannot be used together; pass exactly one")}
	case contact == "" && ticket == "":
		return &usageError{err: errors.New("exactly one of --contact or --ticket is required")}
	}
	return nil
}
