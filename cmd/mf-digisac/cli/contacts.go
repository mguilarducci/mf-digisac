package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/paging"
)

func newContactsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "contacts",
		Short: "Read the Contacts of the Account",
		Long:  `Commands for reading Contacts: the people, groups and broadcast lists the Account talks to.`,
		Example: `  # One Contact, in the Concise view
  mf-digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newContactsListCmd(), newContactsGetCmd())
	return cmd
}

func newContactsListCmd() *cobra.Command {
	var p contact.ListParams
	var typ string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the Contacts of the Account",
		Long: `List every Contact of the Account, oldest first, one page per call. The
output is {items, next_page_token, since, until}; since and until are always
null, because the list has no time window. To read the next page, repeat the
same call with --page-token set to next_page_token; null means the last page.`,
		Example: `  # The first page of the people (no groups or broadcast lists)
  mf-digisac contacts list --type individual

  # Find a Contact by name, phone, e-mail or handle, in one Service
  mf-digisac contacts list --search maria --service 7f8c2b1e-0000-4000-8000-000000000002

  # The next page: the same call plus the token the last one printed
  mf-digisac contacts list --type individual --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// An explicit --type "" is a mistake, not "every type".
			if cmd.Flags().Changed("type") {
				p.Type = contact.Type(typ)
				if !p.Type.IsValid() {
					return &usageError{err: fmt.Errorf("invalid --type %q; valid types: %s", typ, joinValues(contact.ValidTypes()))}
				}
			}
			fields, err := selectFields(cmd, contact.Fields())
			if err != nil {
				return err
			}
			q, err := p.Resolve()
			if err != nil {
				return fmt.Errorf("list contacts: %w", err)
			}
			return runWithApp(cmd, func(ctx context.Context, a app.App) (paging.Page[contact.Contact], error) {
				return a.Contacts.List(ctx, q)
			}, pageOf(fields))
		},
	}
	cmd.Flags().StringVar(&p.Service, "service", "", "Only the Contacts of this Service `id`")
	cmd.Flags().StringVar(&p.Search, "search", "", "Only the Contacts whose names, phone, e-mail or handle hold this `text`, ignoring case")
	cmd.Flags().StringVar(&typ, "type", "", "Only the Contacts of this type: "+joinValues(contact.ValidTypes()))
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	addViewFlags(cmd)
	return cmd
}

func newContactsGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Print one Contact",
		Long: `Print the Contact with this id. The Concise view is the default; --detailed
adds every field, including tags and custom fields, and --fields picks some.`,
		Example: `  # The Concise view
  mf-digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001

  # Every field, with tags and custom fields
  mf-digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001 --detailed

  # Only some fields
  mf-digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001 --fields id,name,tags`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, contact.GetFields())
			if err != nil {
				return err
			}
			return runWithApp(cmd, func(ctx context.Context, a app.App) (contact.Contact, error) {
				return a.Contacts.Get(ctx, args[0])
			}, objectOf(fields))
		},
	}
	addViewFlags(cmd)
	return cmd
}
