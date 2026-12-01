package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/contact"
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
	cmd.AddCommand(newContactsGetCmd())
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
