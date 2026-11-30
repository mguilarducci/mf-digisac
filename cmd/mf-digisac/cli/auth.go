package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/mguilarducci/mf-digisac/internal/app"
	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/user"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage Digisac credentials",
		Long:  `Commands for saving, checking, and removing the Digisac URL and API token.`,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newAuthLoginCmd(), newAuthStatusCmd(), newAuthLogoutCmd())
	return cmd
}

func newAuthLoginCmd() *cobra.Command {
	var url string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Save the Digisac URL and API token",
		Long: `Save the Digisac URL and API token to the config file.
The token is always prompted for and read without echo, so it never lands in
shell history. When stdin is not a terminal, the token is read from stdin.`,
		Example: `  # Interactive
  mf-digisac auth login

  # URL as a flag, token prompted
  mf-digisac auth login --url https://acme.digisac.io/api/v1

  # Token from a secret manager, via stdin
  op read op://vault/digisac/token | mf-digisac auth login --url https://acme.digisac.io/api/v1`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogin(cmd.Context(), cmd.InOrStdin(), cmd.ErrOrStderr(), debugWriter(cmd), url)
		},
	}
	cmd.Flags().StringVar(&url, "url", "", "Digisac URL, with or without /api/v1")
	return cmd
}

func runAuthLogin(ctx context.Context, stdin io.Reader, stderr, debug io.Writer, url string) error {
	in := bufio.NewReader(stdin)

	if url == "" {
		fmt.Fprint(stderr, "Digisac URL (e.g. https://acme.digisac.io/api/v1): ")
		line, err := in.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read URL: %w", err)
		}
		url = strings.TrimSpace(line)
	}
	var token string
	if f, ok := stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		fmt.Fprint(stderr, "API token: ")
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(stderr)
		if err != nil {
			return fmt.Errorf("read token: %w", err)
		}
		token = string(b)
	} else {
		line, err := in.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read token: %w", err)
		}
		token = line
	}
	creds, err := auth.ParseLogin(url, strings.TrimSpace(token))
	if err != nil {
		return fmt.Errorf("invalid login: %w", err)
	}
	if _, err := app.New(creds, debug).Users.Me(ctx); err != nil {
		return fmt.Errorf("token check failed: %w", err)
	}
	path, err := auth.RecordLogin(creds)
	if err != nil {
		return fmt.Errorf("token verified but not saved: %w", err)
	}
	fmt.Fprintf(stderr, "Logged in to %s (saved to %s)\n", creds.URL, path)
	return nil
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show which account the current credentials belong to",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthStatus(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd), isJSONOutput(cmd))
		},
	}
}

// authStatus is what auth status prints: CLI-owned fields only, never the
// API's object for the current User.
type authStatus struct {
	URL   string         `json:"url"`
	User  authStatusUser `json:"user"`
	Token string         `json:"token"`
}

type authStatusUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func runAuthStatus(ctx context.Context, stdout, debug io.Writer, jsonOut bool) error {
	creds, err := auth.Current()
	if err != nil {
		return err //nolint:wrapcheck // auth.Current's error is already the user-facing message ("not authenticated: run ...")
	}
	me, err := app.New(creds, debug).Users.Me(ctx)
	if err != nil {
		return fmt.Errorf("check token: %w", err)
	}
	if jsonOut {
		return printJSON(stdout, newAuthStatus(creds, me))
	}
	fmt.Fprintf(stdout, "URL:   %s\nUser:  %s <%s>\nToken: %s\n", creds.URL, me.Name, me.Email, mask(creds.Token))
	return nil
}

func newAuthStatus(creds auth.Credentials, me user.User) authStatus {
	return authStatus{
		URL:   creds.URL,
		User:  authStatusUser{ID: me.ID, Name: me.Name, Email: me.Email},
		Token: mask(creds.Token),
	}
}

func newAuthLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the saved credentials",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogout(cmd.ErrOrStderr())
		},
	}
}

func runAuthLogout(stderr io.Writer) error {
	if err := auth.RemoveLogin(); err != nil {
		return fmt.Errorf("log out: %w", err)
	}
	fmt.Fprintln(stderr, "Logged out.")
	if os.Getenv("DIGISAC_TOKEN") != "" {
		fmt.Fprintln(stderr, "Note: DIGISAC_TOKEN is still set in your environment.")
	}
	return nil
}

func mask(s string) string {
	if len(s) <= 8 {
		return strings.Repeat("*", len(s))
	}
	return s[:4] + strings.Repeat("*", len(s)-8) + s[len(s)-4:]
}
