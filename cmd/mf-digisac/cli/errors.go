package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/paging"
)

// Code names a kind of failure. Scripts and agents branch on it, never on
// the message. The list is closed: every code the CLI prints is in codes,
// with its exit code.
type Code string

// The codes the CLI prints.
const (
	CodeUsage              Code = "usage_error"
	CodeNotAuthenticated   Code = "not_authenticated"
	CodeTokenRejected      Code = "token_rejected"
	CodeNotFound           Code = "not_found"
	CodeNoFile             Code = "no_file"
	CodeFileExists         Code = "file_exists"
	CodeAPIError           Code = "api_error"
	CodeNetworkError       Code = "network_error"
	CodeUnexpectedResponse Code = "unexpected_response"
	CodeError              Code = "error"
)

// codeInfo is one code of the closed list: its exit code and what it means.
type codeInfo struct {
	Code    Code
	Exit    int
	Meaning string
}

// codes is the closed list of codes, the one place an exit code is set.
// agent-help prints it in this order.
var codes = []codeInfo{
	{CodeUsage, 2, "a command line the CLI does not accept"},
	{CodeNotAuthenticated, 4, "no credentials: the user runs `digisac auth login`"},
	{CodeTokenRejected, 1, "the API rejected the token (401)"},
	{CodeNotFound, 1, "the API has no such resource"},
	{CodeNoFile, 1, "the Message has no File to download"},
	{CodeFileExists, 1, "the file to download already exists: pass --clobber to overwrite it"},
	{CodeAPIError, 1, "any other non-2xx answer from the API"},
	{CodeNetworkError, 1, "a request that got no answer"},
	{CodeUnexpectedResponse, 1, "an answer whose shape the CLI cannot read"},
	{CodeError, 1, "a runtime failure no other code names"},
}

// Error is how every failure is reported: one JSON line on stderr and an
// exit code derived from Code.
type Error struct {
	Code    Code
	Message string
	Hint    string
}

func (e *Error) Error() string { return e.Message }

// ExitCode is the process exit code for e.
func (e *Error) ExitCode() int {
	for _, c := range codes {
		if c.Code == e.Code {
			return c.Exit
		}
	}
	return 1
}

// JSON is the one line main prints on stderr:
// {"error":{"code","message","hint"}}, with hint null when e has none.
func (e *Error) JSON() string {
	var hint *string
	if e.Hint != "" {
		hint = &e.Hint
	}
	b, _ := json.Marshal(struct { //nolint:errcheck,errchkjson // strings only: Marshal cannot fail
		Error errorJSON `json:"error"`
	}{errorJSON{Code: e.Code, Message: e.Message, Hint: hint}})
	return string(b)
}

type errorJSON struct {
	Code    Code    `json:"code"`
	Message string  `json:"message"`
	Hint    *string `json:"hint"`
}

// flagWords are the cli's words for the domain's usage sentinels, which
// name no flag: the flag the user typed, and the advice to add.
var flagWords = []struct {
	sentinel error
	flag     string
	advice   string
}{
	{paging.ErrInvalidLimit, "invalid --limit", ""},
	{paging.ErrInvalidToken, "invalid --page-token", ""},
	{paging.ErrTokenMismatch, "--page-token belongs to another query", "repeat that call's flags"},
	{contact.ErrInvalidType, "invalid --type", ""},
	{activity.ErrInvalidAuthor, "invalid --author", ""},
	{activity.ErrInvalidScope, "exactly one of --contact or --ticket is required", ""},
}

// flagMessage is the message of a domain usage error, with the domain's
// words for what went wrong replaced by the flag the user typed. The
// domain's detail is kept.
func flagMessage(err error) string {
	msg := err.Error()
	if e, ok := errors.AsType[*paging.BoundError](err); ok {
		return strings.Replace(msg, e.Error(), fmt.Sprintf("%s: --%s %q is not %s", paging.ErrInvalidWindow, e.Bound, e.Value, paging.BoundFormats), 1)
	}
	if e, ok := errors.AsType[*paging.OrderError](err); ok {
		return strings.Replace(msg, e.Error(), fmt.Sprintf("%s: --since %s is not before --until %s",
			paging.ErrInvalidWindow, e.Since.Format(time.RFC3339), e.Until.Format(time.RFC3339)), 1)
	}
	if e, ok := errors.AsType[*paging.LimitMismatchError](err); ok {
		return strings.Replace(msg, e.Error(), fmt.Sprintf("--page-token belongs to another query: it was made with --limit %d, not %d; repeat that call's flags", e.Token, e.Query), 1)
	}
	for _, w := range flagWords {
		if errors.Is(err, w.sentinel) {
			msg = strings.Replace(msg, w.sentinel.Error(), w.flag, 1)
			if w.advice != "" {
				msg += "; " + w.advice
			}
			return msg
		}
	}
	return msg
}

// AsError turns what the root command returned into the Error main
// reports. It is the one place that maps errors to codes: a usageError (a
// command line cobra rejected), then the sentinels of internal/, with
// errors.Is.
func AsError(err error) *Error {
	if _, ok := errors.AsType[*usageError](err); ok {
		return &Error{Code: CodeUsage, Message: err.Error(), Hint: usageHint}
	}
	switch {
	case errors.Is(err, auth.ErrInvalidLogin),
		errors.Is(err, paging.ErrInvalidLimit),
		errors.Is(err, paging.ErrInvalidToken),
		errors.Is(err, paging.ErrTokenMismatch),
		errors.Is(err, paging.ErrInvalidWindow),
		errors.Is(err, contact.ErrInvalidType),
		errors.Is(err, activity.ErrInvalidScope),
		errors.Is(err, activity.ErrInvalidAuthor):
		return &Error{Code: CodeUsage, Message: flagMessage(err), Hint: usageHint}
	case errors.Is(err, auth.ErrNotAuthenticated):
		return &Error{Code: CodeNotAuthenticated, Message: "not authenticated", Hint: loginHint}
	case errors.Is(err, digisac.ErrUnauthorized):
		return &Error{Code: CodeTokenRejected, Message: err.Error(), Hint: loginHint}
	case errors.Is(err, activity.ErrNoFile):
		return &Error{Code: CodeNoFile, Message: err.Error()}
	case errors.Is(err, errFileExists):
		return &Error{Code: CodeFileExists, Message: err.Error(), Hint: clobberHint}
	case errors.Is(err, digisac.ErrNotFound):
		return &Error{Code: CodeNotFound, Message: err.Error()}
	case errors.Is(err, digisac.ErrAPI):
		return &Error{Code: CodeAPIError, Message: err.Error()}
	case errors.Is(err, digisac.ErrNetwork):
		return &Error{Code: CodeNetworkError, Message: err.Error()}
	case errors.Is(err, digisac.ErrUnexpectedResponse):
		return &Error{Code: CodeUnexpectedResponse, Message: err.Error()}
	default:
		return &Error{Code: CodeError, Message: err.Error()}
	}
}

// usageError is a command line cobra rejected before a command ran: a bad
// flag (through the root's FlagErrorFunc) or wrong arguments (through
// usageArgs). It is gh's cmdutil.FlagError.
type usageError struct {
	err error
}

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

// flagError is the root's FlagErrorFunc, which every subcommand inherits.
func flagError(_ *cobra.Command, err error) error {
	return &usageError{err: err}
}

// usageArgs makes validate's errors usage errors. Every command's Args goes
// through it; the root's also rejects an unknown command.
func usageArgs(validate cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := validate(cmd, args); err != nil {
			return &usageError{err: err}
		}
		return nil
	}
}

const (
	loginHint   = "Run `digisac auth login`, or set DIGISAC_URL and DIGISAC_TOKEN."
	usageHint   = "Run `digisac --help` for usage."
	clobberHint = "Pass --clobber to overwrite it, or --dir to save it elsewhere."
)
