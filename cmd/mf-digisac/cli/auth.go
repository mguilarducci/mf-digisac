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
		Args:  usageArgs(cobra.NoArgs),
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newAuthLoginCmd(), newAuthStatusCmd(), newAuthLogoutCmd())
	return cmd
}

func newAuthLoginCmd() *cobra.Command {
	var url string
	cmd := &cobra.Command{
		Use:   "login",
		Args:  usageArgs(cobra.NoArgs),
		Short: "Save the Digisac URL and API token",
		Long: `Save the Digisac URL and API token to the config file.
The token is always prompted for and read without echo, so it never lands in
shell history. When stdin is not a terminal, the token is read from stdin.`,
		Example: `  # Interactive
  digisac auth login

  # URL as a flag, token prompted
  digisac auth login --url https://acme.digisac.io/api/v1

  # Token from a secret manager, via stdin
  op read op://vault/digisac/token | digisac auth login --url https://acme.digisac.io/api/v1`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogin(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr(), debugWriter(cmd), url)
		},
	}
	cmd.Flags().StringVar(&url, "url", "", "Digisac URL, with or without /api/v1")
	return cmd
}

// loginResult is what auth login prints.
type loginResult struct {
	URL        string `json:"url"`
	ConfigPath string `json:"config_path"`
}

// runAuthLogin prompts on stderr, which carries only the interactive
// prompts, and prints the result on stdout.
func runAuthLogin(ctx context.Context, stdin io.Reader, stdout, stderr, debug io.Writer, url string) error {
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
		return fmt.Errorf("read login: %w", err)
	}
	if _, err := app.New(creds, debug).Users.Me(ctx); err != nil {
		return fmt.Errorf("token check failed: %w", err)
	}
	path, err := auth.RecordLogin(creds)
	if err != nil {
		return fmt.Errorf("token verified but not saved: %w", err)
	}
	return printJSON(stdout, loginResult{URL: creds.URL, ConfigPath: path})
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Args:  usageArgs(cobra.NoArgs),
		Short: "Show which account the current credentials belong to",
		Example: `  # The URL, the current User and the masked token
  digisac auth status`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthStatus(cmd.Context(), cmd.OutOrStdout(), debugWriter(cmd))
		},
	}
}

// authStatus is what auth status prints: CLI-owned fields only, never the
// API's object for the current User. authStatusFields sets its JSON.
type authStatus struct {
	URL   string
	User  user.User
	Token string
}

// authStatusFields is auth status's hand-written field list, in print order.
// The command has no views, so every field is in the Concise view.
func authStatusFields() []field[authStatus] {
	return []field[authStatus]{
		{"url", true, func(s authStatus) any { return s.URL }},
		{"user", true, func(s authStatus) any { return s.User }},
		{"token", true, func(s authStatus) any { return s.Token }},
	}
}

func runAuthStatus(ctx context.Context, stdout, debug io.Writer) error {
	creds, err := auth.Current()
	if err != nil {
		return fmt.Errorf("read credentials: %w", err)
	}
	me, err := app.New(creds, debug).Users.Me(ctx)
	if err != nil {
		return fmt.Errorf("check token: %w", err)
	}
	status := authStatus{URL: creds.URL, User: me, Token: creds.MaskedToken()}
	return printObject(stdout, status, authStatusFields())
}

func newAuthLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Args:  usageArgs(cobra.NoArgs),
		Short: "Remove the saved credentials",
		Example: `  # Delete the saved URL and token
  digisac auth logout`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogout(cmd.OutOrStdout())
		},
	}
}

// logoutResult is what auth logout prints. TokenInEnv tells that
// DIGISAC_TOKEN is still set, so a token stays in effect.
type logoutResult struct {
	LoggedOut  bool `json:"logged_out"`
	TokenInEnv bool `json:"token_in_env"`
}

func runAuthLogout(stdout io.Writer) error {
	if err := auth.RemoveLogin(); err != nil {
		return fmt.Errorf("log out: %w", err)
	}
	return printJSON(stdout, logoutResult{LoggedOut: true, TokenInEnv: auth.TokenInEnv()})
}
