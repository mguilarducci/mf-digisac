package digisac

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// DownloadFile opens signedURL, the url of a File the API returned for a
// message, and returns its content, which the caller must close. It never
// sends the Digisac token: the URL carries its own signature, and the token
// must not reach another host. A non-2xx answer is an error as for any
// route, and a failure while reading the content wraps ErrNetwork.
func (c *Client) DownloadFile(ctx context.Context, signedURL string) (io.ReadCloser, error) {
	u, err := url.Parse(signedURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, fmt.Errorf("%w: the file url is not an http(s) URL", ErrUnexpectedResponse)
	}
	// The signature is in the query; the trace and the errors leave it out.
	shown := u.Scheme + "://" + u.Host + u.EscapedPath()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, signedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GET %s: build request: %w", shown, err)
	}
	c.tracef("> %s %s?***\n", req.Method, shown)
	resp, err := c.http.Do(req)
	if err != nil {
		// Not the *url.Error itself: it holds the signed URL.
		return nil, fmt.Errorf("%w: GET %s: %w", ErrNetwork, shown, unwrapURLError(err))
	}
	c.tracef("< %s\n", resp.Status)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096)) //nolint:errcheck // the status is the error; the body only adds detail
		return nil, fmt.Errorf("GET %s: %w", shown, checkStatus(resp, body))
	}
	return networkBody{resp.Body}, nil
}

// unwrapURLError is the cause of a *url.Error, without the URL it names.
func unwrapURLError(err error) error {
	if ue, ok := err.(*url.Error); ok { //nolint:errorlint // Do returns a *url.Error itself, never wrapped
		return ue.Err
	}
	return err
}

// networkBody is a response body whose read errors wrap ErrNetwork.
type networkBody struct {
	io.ReadCloser
}

func (b networkBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && err != io.EOF { //nolint:errorlint // Read returns io.EOF itself, never wrapped
		return n, fmt.Errorf("%w: read file: %w", ErrNetwork, err)
	}
	return n, err //nolint:wrapcheck // io.EOF must reach io.Copy unwrapped
}
