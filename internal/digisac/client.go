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
	return &Client{baseURL: baseURL, token: token, debug: debug, http: http.DefaultClient}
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

// getPage fetches the page of path that p selects.
func getPage[T any](ctx context.Context, c *Client, path string, q url.Values, p PageParams) (Page[T], error) {
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("perPage", strconv.Itoa(p.PerPage))
	var res Page[T]
	if err := c.get(ctx, path+"?"+q.Encode(), &res); err != nil {
		return Page[T]{}, err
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
		return fmt.Errorf("%w: GET %s: %w", ErrUnexpectedResponse, path, err)
	}
	return nil
}

// fetch sends GET path with the token and returns the body of a 2xx
// response.
func (c *Client) fetch(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("GET %s: build request: %w", path, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	c.tracef("> %s %s\n> Authorization: Bearer ***\n", req.Method, req.URL)
	resp, err := c.http.Do(req)
	if err != nil {
		// The *url.Error from Do already names the method and URL.
		return nil, fmt.Errorf("%w: %w", ErrNetwork, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: GET %s: read response: %w", ErrNetwork, path, err)
	}
	c.tracef("< %s\n%s\n", resp.Status, raw)
	if err := checkStatus(resp, raw); err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	return raw, nil
}

// tracef writes to the debug writer, if any. The token never reaches it.
func (c *Client) tracef(format string, args ...any) {
	if c.debug != nil {
		fmt.Fprintf(c.debug, format, args...)
	}
}
