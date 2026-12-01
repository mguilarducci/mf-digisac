package cli

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
	cmd.AddCommand(newMessagesListCmd(), newMessagesGetCmd(), newMessagesDownloadCmd())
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
			if err := checkScope(p.Contact, p.Ticket); err != nil {
				return err
			}
			if author != "" {
				p.Author = activity.AuthorFilter(author)
				if !p.Author.IsValid() {
					return &usageError{err: fmt.Errorf("invalid --author %q; valid authors: %s", author, joinValues(activity.ValidAuthorFilters()))}
				}
			}
			fields, err := selectFields(cmd, fieldsOf(activity.MessageFields()))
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
  mf-digisac messages get 7f8c2b1e-0000-4000-8000-000000000005

  # Every field
  mf-digisac messages get 7f8c2b1e-0000-4000-8000-000000000005 --detailed`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := selectFields(cmd, fieldsOf(activity.MessageGetFields()))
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

func newMessagesDownloadCmd() *cobra.Command {
	var dir string
	var clobber bool
	cmd := &cobra.Command{
		Use:   "download <id>",
		Short: "Save the File of one Message",
		Long: `Save the File of the Message with this id (a photo, audio or document)
into --dir under the API's public file name, and print {path, name,
mimetype}. An existing file is never overwritten unless --clobber is set
(file_exists otherwise). A Message without a File is no_file; an id of a
Comment or an Event is not_found.`,
		Example: `  # Save a Message's File into the current directory
  mf-digisac messages download 7f8c2b1e-0000-4000-8000-000000000005

  # Into another directory, replacing a file of the same name
  mf-digisac messages download 7f8c2b1e-0000-4000-8000-000000000005 --dir ./files --clobber`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Checked before the credentials are read, so a usage error
			// never depends on them.
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				return &usageError{err: fmt.Errorf("--dir %q is not a directory", dir)}
			}
			return runMessagesDownload(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), args[0], dir, clobber)
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Save the File into this existing `directory`")
	cmd.Flags().BoolVar(&clobber, "clobber", false, "Overwrite a file of the same name in --dir")
	return cmd
}

// errFileExists is a download whose target file already exists without
// --clobber.
var errFileExists = errors.New("file exists")

// downloaded is what messages download prints.
type downloaded struct {
	Path     string  `json:"path"`
	Name     string  `json:"name"`
	Mimetype *string `json:"mimetype"`
}

func runMessagesDownload(ctx context.Context, stdout, debug io.Writer, id, dir string, clobber bool) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	d, err := app.New(creds, debug).Activities.File(ctx, id)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	defer d.Content.Close()
	if err := writeFile(dir, d.Name, d.Content, clobber); err != nil {
		return err
	}
	return printJSON(stdout, downloaded{Path: filepath.Join(dir, d.Name), Name: d.Name, Mimetype: d.Mimetype})
}

// writeFile creates name in dir and copies content into it. It opens dir
// as an os.Root, so the name can never leave it. Without clobber it creates
// name itself (createNew); with clobber it replaces name only once the new
// content is whole (replace).
func writeFile(dir, name string, content io.Reader, clobber bool) error {
	path := filepath.Join(dir, name)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open --dir %s: %w", dir, err)
	}
	defer root.Close()
	if clobber {
		return replace(root, path, name, content)
	}
	return createNew(root, path, name, content)
}

// createNew creates name in root, failing with errFileExists when it
// exists, and copies content into it. A copy that fails removes what it
// wrote, as gh's release download does.
func createNew(root *os.Root, path, name string, content io.Reader) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if os.IsExist(err) {
		return fmt.Errorf("%w: %s", errFileExists, path)
	}
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := copyClose(f, content); err != nil {
		return fmt.Errorf("write %s: %w", path, errors.Join(err, root.Remove(name)))
	}
	return nil
}

// replace writes content to a temp file beside name in root and renames it
// over name only once the copy and the close succeed, so a failed download
// leaves the old file as it was; a failure removes only the temp file.
func replace(root *os.Root, path, name string, content io.Reader) error {
	tmp := tempName(name)
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	err = copyClose(f, content)
	if err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", path, errors.Join(err, root.Remove(tmp)))
	}
	return nil
}

// copyClose copies content into f and closes it.
func copyClose(f *os.File, content io.Reader) error {
	_, err := io.Copy(f, content)
	return errors.Join(err, f.Close())
}

// tempName is a fresh hidden name beside name, for a file that replaces
// name only once it is whole.
func tempName(name string) string {
	return "." + name + "." + rand.Text() + ".tmp"
}
