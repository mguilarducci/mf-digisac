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
			fields, err := selectFields(cmd, contactFields())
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

// contactFields is the domain's field list, as the renderer reads it.
func contactFields() []field[contact.Contact] {
	var out []field[contact.Contact]
	for _, f := range contact.Fields() {
		out = append(out, field[contact.Contact]{name: f.Name, concise: f.Concise, value: f.Value})
	}
	return out
}
