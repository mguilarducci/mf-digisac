package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/paging"
	"github.com/mguilarducci/mf-digisac/internal/schema"
)

// runWithApp is what every resource command does once its flags are
// checked: read the credentials, build the app, call it with call, and
// write what call returns with write. A command checks its flags, and
// resolves its list query, before it calls runWithApp, so a usage error
// never depends on the credentials. call's error is returned as it is: the
// domain gave it its context.
func runWithApp[T any](cmd *cobra.Command, call func(context.Context, app.App) (T, error), write func(io.Writer, T) error) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	v, err := call(cmd.Context(), app.New(creds, debugWriter(cmd)))
	if err != nil {
		return err
	}
	return write(cmd.OutOrStdout(), v)
}

// objectOf prints a resource as one object holding fields.
func objectOf[T any](fields []schema.Field[T]) func(io.Writer, T) error {
	return func(w io.Writer, v T) error { return printObject(w, v, fields) }
}

// pageOf prints a page as the list envelope, each item holding fields.
func pageOf[T any](fields []schema.Field[T]) func(io.Writer, paging.Page[T]) error {
	return func(w io.Writer, page paging.Page[T]) error { return printPage(w, page, fields) }
}
