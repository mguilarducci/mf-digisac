package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/contact"
)

func newContactsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "contacts",
		Short: "Read the Contacts of the Account",
		Long:  `Commands for reading Contacts: the people, groups and broadcast lists the Account talks to.`,
		Args:  usageArgs(cobra.NoArgs),
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newContactsListCmd(), newContactsGetCmd())
	return cmd
}

func newContactsListCmd() *cobra.Command {
	var p contact.ListParams
	var typ string
	cmd := &cobra.Command{
		Use:   useList,
		Short: "List the Contacts of the Account",
		Long: `List every Contact of the Account, oldest first, one page per call. The
output is {items, next_page_token, since, until}; since and until are always
null, because the list has no time window. To read the next page, repeat the
same call with --page-token set to next_page_token; null means the last page.`,
		Example: `  # The first page of the people (no groups or broadcast lists)
  digisac contacts list --type individual

  # Find a Contact by name, phone, e-mail or handle, in one Service
  digisac contacts list --search maria --service 7f8c2b1e-0000-4000-8000-000000000002

  # The next page: the same call plus the token the last one printed
  digisac contacts list --type individual --page-token <next_page_token>`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if typ != "" {
				p.Type = contact.Type(typ)
				if !p.Type.IsValid() {
					return &usageError{err: fmt.Errorf("invalid --type %q; valid types: %s", typ, joinValues(contact.ValidTypes()))}
				}
			}
			fields, err := selectFields(cmd, contactFields(contact.Fields()))
			if err != nil {
				return err
			}
			// Resolved before the credentials are read, so a usage error
			// never depends on them.
			q, err := p.Resolve()
			if err != nil {
				return fmt.Errorf("list contacts: %w", err)
			}
			return runContactsList(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), q, fields)
		},
	}
	cmd.Flags().StringVar(&p.Service, "service", "", "Only the Contacts of this Service `id`")
	cmd.Flags().StringVar(&p.Search, "search", "", "Only the Contacts whose names, phone, e-mail or handle hold this `text`, ignoring case")
	cmd.Flags().StringVar(&typ, "type", "", "Only the Contacts of this type: "+joinValues(contact.ValidTypes()))
	addPageFlags(cmd, &p.Limit, &p.PageToken)
	addViewFlags(cmd)
	return cmd
}

func runContactsList(ctx context.Context, stdout, debug io.Writer, q contact.ListQuery, fields []field[contact.Contact]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	page, err := app.New(creds, debug).Contacts.List(ctx, q)
	if err != nil {
		return fmt.Errorf("list contacts: %w", err)
	}
	return printPage(stdout, page, fields)
}

func newContactsGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   useGet,
		Short: "Print one Contact",
		Long: `Print the Contact with this id. The Concise view is the default; --detailed
adds every field, including tags and custom fields, and --fields picks some.`,
		Example: `  # The Concise view
  digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001

  # Every field, with tags and custom fields
  digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001 --detailed

  # Only some fields
  digisac contacts get 7f8c2b1e-0000-4000-8000-000000000001 --fields id,name,tags`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, contactFields(contact.GetFields()))
			if err != nil {
				return err
			}
			return runContactsGet(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), args[0], fields)
		},
	}
	addViewFlags(cmd)
	return cmd
}

func runContactsGet(ctx context.Context, stdout, debug io.Writer, id string, fields []field[contact.Contact]) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	c, err := app.New(creds, debug).Contacts.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("read contact: %w", err)
	}
	return printObject(stdout, c, fields)
}

// contactFields is a domain field list, as the renderer reads it.
func contactFields(fields []contact.Field) []field[contact.Contact] {
	var out []field[contact.Contact]
	for _, f := range fields {
		out = append(out, field[contact.Contact]{name: f.Name, concise: f.Concise, value: f.Value})
	}
	return out
}
