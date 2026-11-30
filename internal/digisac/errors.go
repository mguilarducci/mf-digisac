package digisac

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// The outcomes a caller acts on. Each error the client returns wraps at most
// these, with the status and the API's message kept in the error text.
var (
	// ErrAPI is any non-2xx response. ErrNotFound and ErrUnauthorized wrap it.
	ErrAPI = errors.New("digisac API error")
	// ErrNotFound is a 404 response.
	ErrNotFound = errors.New("not found")
	// ErrUnauthorized is a 401 response: the API rejected the token.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrNetwork is a request that got no response.
	ErrNetwork = errors.New("network error")
	// ErrUnexpectedResponse is a response body that does not decode, or
	// lacks a field the object cannot exist without.
	ErrUnexpectedResponse = errors.New("unexpected response")
)

// checkStatus returns nil for a 2xx response, else an error wrapping ErrAPI
// (and ErrNotFound or ErrUnauthorized for 404 and 401) that names the status
// and the API's message.
func checkStatus(resp *http.Response, body []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	err := fmt.Errorf("%w: %s: %s", ErrAPI, resp.Status, apiMessage(body))
	switch resp.StatusCode {
	case http.StatusNotFound:
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: %w", ErrUnauthorized, err)
	default:
		return err
	}
}

// apiMessage returns the "message" of a JSON error body, else the body itself.
func apiMessage(body []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &e) == nil && e.Message != "" {
		return e.Message
	}
	return strings.TrimSpace(string(body))
}
