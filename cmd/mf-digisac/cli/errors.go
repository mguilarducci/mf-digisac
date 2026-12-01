package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
	{CodeNotAuthenticated, 4, "no credentials: the user runs `mf-digisac auth login`"},
	{CodeTokenRejected, 1, "the API rejected the token (401)"},
	{CodeNotFound, 1, "the API has no such resource"},
	{CodeNoFile, 1, "the Message has no File to download"},
	{CodeFileExists, 1, "the file to download already exists"},
	{CodeAPIError, 1, "any other non-2xx answer from the API"},
	{CodeNetworkError, 1, "a request that got no answer, or an answer whose body could not be read"},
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

// usageSentinel is one usage sentinel of internal/ (exit 2) and how the
// cli words an error that wraps it: word returns the cli's words for the
// typed domain error inside err, and that error. A nil word keeps err's own
// words.
type usageSentinel struct {
	sentinel error
	word     func(err error) (string, error)
}

// usageSentinels is every usage sentinel of internal/, the one place that
// makes one a usage error and names its flag. The domain words its errors
// without CLI flags and gives their parts in typed fields; the cli words
// the typed error from those fields, with the flag the user typed, after
// the context that wraps it.
var usageSentinels = []usageSentinel{
	{auth.ErrInvalidLogin, nil},
	{digisac.ErrInvalidID, nil},
	{paging.ErrInvalidToken, wordInput},
	{paging.ErrTokenMismatch, wordMismatch},
	{paging.ErrInvalidWindow, wordWindow},
	{activity.ErrInvalidScope, wordScope},
	{contact.ErrInvalidType, wordType},
	{activity.ErrInvalidAuthor, wordAuthor},
}

// inputFlags is the flag the user typed for each input of a list.
var inputFlags = map[paging.Input]string{
	paging.InputPageToken: "--page-token",
}

// boundFlags is the flag the user typed for each bound of a Time window.
var boundFlags = map[paging.Bound]string{
	paging.BoundSince: "--since",
	paging.BoundUntil: "--until",
}

// scopeFlags is the flag the user typed for each scope of an Activity list.
var scopeFlags = map[activity.Scope]string{
	activity.ScopeContact: "--contact",
	activity.ScopeTicket:  "--ticket",
}

// asUsage is the cli's message for err when it wraps a usage sentinel of
// internal/, and whether it does: the context the calls added around the
// typed domain error, then the cli's words for that error.
func asUsage(err error) (string, bool) {
	for _, u := range usageSentinels {
		if !errors.Is(err, u.sentinel) {
			continue
		}
		if u.word == nil {
			return err.Error(), true
		}
		words, inner := u.word(err)
		if inner == nil {
			return err.Error(), true
		}
		return wrapContext(err, inner) + words, true
	}
	return "", false
}

// wrapContext is what the wrappers of err added before inner, its innermost
// typed error: each wraps with "<context>: %w", so err's text is that
// context followed by inner's own text, which the cli words anew.
func wrapContext(err, inner error) string {
	ctx, ok := strings.CutSuffix(err.Error(), inner.Error())
	if !ok {
		return ""
	}
	return ctx
}

// wordInput words a *paging.InputError of an invalid input: "invalid
// --page-token: <reason>".
func wordInput(err error) (string, error) {
	e, ok := errors.AsType[*paging.InputError](err)
	if !ok {
		return "", nil
	}
	return "invalid " + inputFlags[e.Input] + ": " + e.Reason, e
}

// wordMismatch words a page token of another query, by its page size
// (*paging.LimitMismatchError) or its filters (*paging.InputError).
func wordMismatch(err error) (string, error) {
	const head, advice = "--page-token belongs to another query: ", "; repeat that call's flags"
	if e, ok := errors.AsType[*paging.LimitMismatchError](err); ok {
		return fmt.Sprintf("%sit was made with %s, and this call has %s%s", head, limitWords(e.Token), limitWords(e.Query), advice), e
	}
	if e, ok := errors.AsType[*paging.InputError](err); ok {
		return head + e.Reason + advice, e
	}
	return "", nil
}

// limitWords words a page size as the --limit that gave it; nil is none.
func limitWords(n *int) string {
	if n == nil {
		return "no --limit"
	}
	return "--limit " + strconv.Itoa(*n)
}

// wordWindow words a Time window that can't be used, by its bound
// (*paging.BoundError) or its order (*paging.OrderError).
func wordWindow(err error) (string, error) {
	if e, ok := errors.AsType[*paging.BoundError](err); ok {
		return fmt.Sprintf("%s: %s %q is not %s", paging.ErrInvalidWindow, boundFlags[e.Bound], e.Value, paging.BoundFormats), e
	}
	if e, ok := errors.AsType[*paging.OrderError](err); ok {
		return fmt.Sprintf("%s: %s %s is not before %s %s", paging.ErrInvalidWindow,
			boundFlags[paging.BoundSince], e.Since.Format(time.RFC3339), boundFlags[paging.BoundUntil], e.Until.Format(time.RFC3339)), e
	}
	return "", nil
}

// wordScope words an Activity list not scoped by exactly one non-empty id
// (*activity.ScopeError), by the scopes given.
func wordScope(err error) (string, error) {
	e, ok := errors.AsType[*activity.ScopeError](err)
	if !ok {
		return "", nil
	}
	switch len(e.Given) {
	case 0:
		return "exactly one of " + scopeFlags[activity.ScopeContact] + " or " + scopeFlags[activity.ScopeTicket] + " is required", e
	case 1:
		return scopeFlags[e.Given[0]] + " must not be empty", e
	default:
		return scopeFlags[e.Given[0]] + " and " + scopeFlags[e.Given[1]] + " cannot be used together; pass exactly one", e
	}
}

// wordType words a --type that is no Contact Type (*contact.TypeError), with
// the valid ones.
func wordType(err error) (string, error) {
	e, ok := errors.AsType[*contact.TypeError](err)
	if !ok {
		return "", nil
	}
	return fmt.Sprintf("invalid --type %q; valid types: %s", e.Value, joinValues(contact.ValidTypes())), e
}

// wordAuthor words an --author that is no AuthorFilter
// (*activity.AuthorError), with the valid ones.
func wordAuthor(err error) (string, error) {
	e, ok := errors.AsType[*activity.AuthorError](err)
	if !ok {
		return "", nil
	}
	return fmt.Sprintf("invalid --author %q; valid authors: %s", e.Value, joinValues(activity.ValidAuthorFilters())), e
}

// AsError turns what the root command returned into the Error main
// reports. It is the one place that maps errors to codes: a usageError (a
// command line cobra rejected), then the usage sentinels of internal/
// (usageSentinels), then its other sentinels, with errors.Is.
func AsError(err error) *Error {
	if _, ok := errors.AsType[*usageError](err); ok {
		return &Error{Code: CodeUsage, Message: err.Error(), Hint: usageHint()}
	}
	if msg, ok := asUsage(err); ok {
		return &Error{Code: CodeUsage, Message: msg, Hint: usageHint()}
	}
	// cobra rejects an unknown command while it resolves the command line,
	// with a plain error; gh's main recognizes it the same way.
	if strings.HasPrefix(err.Error(), "unknown command ") {
		return &Error{Code: CodeUsage, Message: err.Error(), Hint: usageHint()}
	}
	switch {
	case errors.Is(err, auth.ErrNotAuthenticated):
		return &Error{Code: CodeNotAuthenticated, Message: "not authenticated", Hint: loginHint()}
	case errors.Is(err, digisac.ErrUnauthorized):
		return &Error{Code: CodeTokenRejected, Message: err.Error(), Hint: loginHint()}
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

// usageArgsTree makes the argument errors of cmd and its subcommands usage
// errors, for commands cobra builds itself; one without Args takes none.
func usageArgsTree(cmd *cobra.Command) {
	validate := cmd.Args
	if validate == nil {
		validate = cobra.NoArgs
	}
	cmd.Args = usageArgs(validate)
	// cobra only checks the arguments of a runnable command: a bare noun
	// would print its help for any argument.
	if !cmd.Runnable() {
		cmd.RunE = func(c *cobra.Command, _ []string) error { return c.Help() }
	}
	for _, c := range cmd.Commands() {
		usageArgsTree(c)
	}
}

// clobberHint tells how to save a File whose name is already taken.
const clobberHint = "Pass --clobber to overwrite it, or --dir to save it elsewhere."

// loginHint tells how to give the CLI credentials, naming the command as the
// user runs it.
func loginHint() string {
	return "Run `" + commandName() + " auth login`, or set DIGISAC_URL and DIGISAC_TOKEN."
}

// usageHint points to the help, naming the command as the user runs it.
func usageHint() string { return "Run `" + commandName() + " --help` for usage." }
