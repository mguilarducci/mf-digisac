// Package digisac is the wire client for the Digisac REST API: the HTTP
// client, the wire structs that mirror the API, and the error sentinels. It
// imports no package of this module and never reads the environment.
package digisac

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Client calls the Digisac API routes the CLI allows, one method per route.
type Client struct {
	baseURL string
	token   string
	debug   io.Writer
	http    *http.Client
}

// New returns a client for the Digisac URL baseURL (without /api/v1) and the
// API token. A non-nil debug writer receives a trace of each request and
// response body; nil turns it off.
func New(baseURL, token string, debug io.Writer) *Client {
	return &Client{baseURL: baseURL, token: token, debug: debug, http: noRedirects}
}

// noRedirects is http.DefaultClient without following redirects: a 3xx
// reaches checkStatus as the non-2xx status it is, and the trace shows it.
var noRedirects = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// User is the authenticated user as GET /me returns it.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Page is the envelope a list route answers with: the page's records and,
// when the API sends it, the number of its last page.
type Page[T any] struct {
	Data     []T      `json:"data"`
	LastPage Opt[int] `json:"lastPage"`
}

// PageParams selects one page of PerPage items of a list.
type PageParams struct {
	Page    int
	PerPage int
}

// Message is a message as GET /messages returns it.
type Message struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	IsFromMe  bool   `json:"isFromMe"`
	IsFromBot bool   `json:"isFromBot"`
	Type      string `json:"type"`
	Text      string `json:"text"`
}

// UnmarshalJSON decodes a message, reading a text that is not a JSON string
// as empty.
func (m *Message) UnmarshalJSON(b []byte) error {
	type alias Message
	aux := struct {
		*alias

		Text json.RawMessage `json:"text"`
	}{alias: (*alias)(m)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return fmt.Errorf("decode message: %w", err)
	}
	m.Text = ""
	var text string
	if json.Unmarshal(aux.Text, &text) == nil {
		m.Text = text
	}
	return nil
}

// ListMessagesParams selects one page of the messages of ContactID.
type ListMessagesParams struct {
	PageParams

	ContactID string
}

// ListMessages returns one page of one contact's messages, newest first
// (GET /api/v1/messages).
func (c *Client) ListMessages(ctx context.Context, p ListMessagesParams) ([]Message, error) {
	q := url.Values{}
	q.Set("where[contactId]", p.ContactID)
	q.Set("order[0][0]", "timestamp")
	q.Set("order[0][1]", "DESC")
	res, err := getPage[Message](ctx, c, "/api/v1/messages", q, p.PageParams)
	return res.Data, err
}

// getPage fetches the page of path that p selects.
func getPage[T any](ctx context.Context, c *Client, path string, q url.Values, p PageParams) (Page[T], error) {
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("perPage", strconv.Itoa(p.PerPage))
	var res Page[T]
	full := path + "?" + q.Encode()
	if err := c.get(ctx, full, &res); err != nil {
		return Page[T]{}, err
	}
	// An empty page is "data": []; a page without the array is not one.
	if res.Data == nil {
		return Page[T]{}, fmt.Errorf("%w: GET %s: no data array", ErrUnexpectedResponse, shown(full))
	}
	return res, nil
}

// Me returns the authenticated user (GET /api/v1/me).
func (c *Client) Me(ctx context.Context) (User, error) {
	var out User
	if err := c.get(ctx, "/api/v1/me", &out); err != nil {
		return User{}, err
	}
	return out, nil
}

// get fetches path and decodes the body into out.
func (c *Client) get(ctx context.Context, path string, out any) error {
	raw, err := c.fetch(ctx, path)
	if err != nil {
		return err
	}
	return decode(path, raw, out)
}

// decode reads raw, the body of path, into out.
func decode(path string, raw []byte, out any) error {
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%w: GET %s: %w", ErrUnexpectedResponse, shown(path), err)
	}
	return nil
}

// fetch sends GET path with the token and returns the body of a 2xx
// response.
func (c *Client) fetch(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("GET %s: build request: %w", shown(path), err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	c.tracef("> %s %s\n> Authorization: Bearer ***\n", req.Method, req.URL)
	resp, err := c.http.Do(req)
	if err != nil {
		// Not the *url.Error itself: its URL holds the query's values.
		return nil, fmt.Errorf("%w: GET %s: %w", ErrNetwork, shown(path), unwrapURLError(err))
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(resp.Body)
	c.tracef("< %s\n%s\n", resp.Status, c.redact(raw))
	if err := checkStatus(resp, raw); err != nil {
		if readErr != nil {
			return nil, fmt.Errorf("GET %s: %w (read response: %w)", shown(path), err, readErr)
		}
		return nil, fmt.Errorf("GET %s: %w", shown(path), err)
	}
	if readErr != nil {
		return nil, fmt.Errorf("%w: GET %s: read response: %w", ErrNetwork, shown(path), readErr)
	}
	return raw, nil
}

// shown is path as errors name it: its query keeps its keys, and every value
// is ***. A value can be what the user searched for, such as a phone number
// or an e-mail, and errors reach stderr without DIGISAC_DEBUG.
func shown(path string) string {
	p, query, ok := strings.Cut(path, "?")
	if !ok {
		return path
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		return p + "?***"
	}
	keys := slices.Sorted(maps.Keys(values))
	for i, k := range keys {
		keys[i] = k + "=***"
	}
	return p + "?" + strings.Join(keys, "&")
}

// unwrapURLError is the cause of a *url.Error, without the URL it names.
func unwrapURLError(err error) error {
	if ue, ok := err.(*url.Error); ok { //nolint:errorlint // Do returns a *url.Error itself, never wrapped
		return ue.Err
	}
	return err
}

// redact returns body with every copy of the token replaced by ***, so a
// response that echoes the token never puts it in the trace.
func (c *Client) redact(body []byte) string {
	if c.token == "" {
		return string(body)
	}
	return strings.ReplaceAll(string(body), c.token, "***")
}

// tracef writes to the debug writer, if any. The token never reaches it.
func (c *Client) tracef(format string, args ...any) {
	if c.debug != nil {
		fmt.Fprintf(c.debug, format, args...)
	}
}
