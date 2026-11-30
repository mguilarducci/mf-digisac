package cli

import (
	"encoding/json"
	"errors"

	"github.com/spf13/cobra"

	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// Code names a kind of failure. Scripts and agents branch on it, never on
// the message. The list is closed: every code the CLI prints is a constant
// here, with its exit code in ExitCode.
type Code string

// The codes the CLI prints.
const (
	// CodeUsage is a command line the CLI does not accept.
	CodeUsage Code = "usage_error"
	// CodeNotAuthenticated is missing credentials, the only code that exits 4.
	CodeNotAuthenticated Code = "not_authenticated"
	// CodeTokenRejected is a token the API rejected (401).
	CodeTokenRejected Code = "token_rejected"
	// CodeNotFound is a resource the API does not have.
	CodeNotFound Code = "not_found"
	// CodeAPIError is any other non-2xx answer from the API.
	CodeAPIError Code = "api_error"
	// CodeNetworkError is a request that got no answer.
	CodeNetworkError Code = "network_error"
	// CodeUnexpectedResponse is an answer whose shape the CLI cannot read.
	CodeUnexpectedResponse Code = "unexpected_response"
	// CodeError is a runtime failure no other code names.
	CodeError Code = "error"
)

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
	switch e.Code {
	case CodeUsage:
		return 2
	case CodeNotAuthenticated:
		return 4
	case CodeTokenRejected, CodeNotFound, CodeAPIError, CodeNetworkError,
		CodeUnexpectedResponse, CodeError:
		return 1
	}
	return 1
}

// JSON is the one line main prints on stderr:
// {"error":{"code","message","hint"}}.
func (e *Error) JSON() string {
	b, err := json.Marshal(struct {
		Error errorJSON `json:"error"`
	}{errorJSON{Code: e.Code, Message: e.Message, Hint: e.Hint}})
	if err != nil {
		// Three strings always marshal; keep the contract anyway.
		return `{"error":{"code":"error","message":"marshal error","hint":""}}`
	}
	return string(b)
}

type errorJSON struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

// AsError turns what the root command returned into the Error main
// reports. A command's own failures are already Errors (see
// reportRunErrors); anything else came from cobra before a command ran (an
// unknown command or flag, a bad flag value, a wrong number of arguments)
// and is a usage error.
func AsError(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	return &Error{Code: CodeUsage, Message: err.Error(), Hint: usageHint}
}

// runError is the one place that maps the sentinels of internal/ to codes,
// for an error a command returned.
func runError(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	switch {
	case errors.Is(err, auth.ErrInvalidLogin):
		return &Error{Code: CodeUsage, Message: err.Error(), Hint: usageHint}
	case errors.Is(err, auth.ErrNotAuthenticated):
		return &Error{Code: CodeNotAuthenticated, Message: "not authenticated", Hint: loginHint}
	case errors.Is(err, digisac.ErrUnauthorized):
		return &Error{Code: CodeTokenRejected, Message: err.Error(), Hint: loginHint}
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

// reportRunErrors makes every command in the tree return its failures as
// Errors, so AsError can tell them from cobra's usage errors.
func reportRunErrors(cmd *cobra.Command) {
	if run := cmd.RunE; run != nil {
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			if err := run(cmd, args); err != nil {
				return runError(err)
			}
			return nil
		}
	}
	for _, sub := range cmd.Commands() {
		reportRunErrors(sub)
	}
}

const (
	loginHint = "Run `digisac auth login`, or set DIGISAC_URL and DIGISAC_TOKEN."
	usageHint = "Run `digisac --help` for usage."
)
