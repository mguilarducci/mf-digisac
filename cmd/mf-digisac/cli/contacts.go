package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/cmd/mf-digisac/cli/api"
)

func newContactsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "contacts",
		Aliases: []string{"contact"},
		Short:   "Manage contacts",
		Long:    `Commands for listing Digisac contacts.`,
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newContactsListCmd())
	return cmd
}

func newContactsListCmd() *cobra.Command {
	var p api.ListContactsParams
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List contacts",
		Example: `  # First page as a table
  digisac contacts list

  # Every page, as JSON
  digisac contacts list --all -o json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			format, err := listFormat(cmd)
			if err != nil {
				return err
			}
			return runContactsList(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), format, p)
		},
	}
	bindPageFlags(cmd.Flags(), &p.PageParams)
	return cmd
}

// contactsView shows one contact per row and its raw API object as JSON.
var contactsView = listView[api.Contact]{
	noun:    "contacts",
	headers: []string{"ID", "NAME", "NUMBER", "SERVICE"},
	row: func(ct api.Contact) []string {
		return []string{ct.ID, ct.Name, ct.Data.Number, ct.ServiceID}
	},
	raw: func(ct api.Contact) json.RawMessage { return ct.Raw },
}

func runContactsList(ctx context.Context, stdout, stderr io.Writer, format outputFormat, p api.ListContactsParams) error {
	c, err := api.New()
	if err != nil {
		return err //nolint:wrapcheck // api.New's error is already the user-facing message ("not authenticated: run ...")
	}

	contacts, err := c.ListContacts(ctx, p)
	if err != nil {
		return fmt.Errorf("list contacts: %w", err)
	}
	return renderList(stdout, stderr, format, contacts, contactsView)
}
