// Package digisac is the wire client for the Digisac REST API: the HTTP
// client, the wire structs that mirror the API, and the error sentinels. It
// imports no package of this module and never reads the environment.
package digisac

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// page is the paginated envelope returned by list endpoints, decoding only
// the items.
type page[T any] struct {
	Data []T `json:"data"`
}

// PageParams selects one page of PerPage items of a list.
type PageParams struct {
	Page    int
	PerPage int
}

// Contact is a contact as GET /contacts returns it.
type Contact struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ServiceID string `json:"serviceId"`
	Data      struct {
		Number string `json:"number"`
	} `json:"data"`
}

// ListContacts returns one page of contacts (GET /api/v1/contacts).
func (c *Client) ListContacts(ctx context.Context, p PageParams) ([]Contact, error) {
	return getPage[Contact](ctx, c, "/api/v1/contacts", url.Values{}, p)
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
	return getPage[Message](ctx, c, "/api/v1/messages", q, p.PageParams)
}

// getPage fetches the page of path that p selects.
func getPage[T any](ctx context.Context, c *Client, path string, q url.Values, p PageParams) ([]T, error) {
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("perPage", strconv.Itoa(p.PerPage))
	var res page[T]
	if err := c.get(ctx, path+"?"+q.Encode(), &res); err != nil {
		return nil, err
	}
	return res.Data, nil
}

// Me returns the authenticated user (GET /api/v1/me).
func (c *Client) Me(ctx context.Context) (User, error) {
	var out User
	if err := c.get(ctx, "/api/v1/me", &out); err != nil {
		return User{}, err
	}
	return out, nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("GET %s: build request: %w", path, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	c.tracef("> %s %s\n> Authorization: Bearer ***\n", req.Method, req.URL)
	resp, err := c.http.Do(req)
	if err != nil {
		// The *url.Error from Do already names the method and URL.
		return fmt.Errorf("%w: %w", ErrNetwork, err)
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(resp.Body)
	c.tracef("< %s\n%s\n", resp.Status, c.redact(raw))
	if err := checkStatus(resp, raw); err != nil {
		if readErr != nil {
			return fmt.Errorf("GET %s: %w (read response: %w)", path, err, readErr)
		}
		return fmt.Errorf("GET %s: %w", path, err)
	}
	if readErr != nil {
		return fmt.Errorf("%w: GET %s: read response: %w", ErrNetwork, path, readErr)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%w: GET %s: %w", ErrUnexpectedResponse, path, err)
	}
	return nil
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
