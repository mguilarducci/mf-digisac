package digisac

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// DownloadFile opens signedURL, the url of a File the API returned for a
// message, and returns its content, which the caller must close. It never
// sends the Digisac token: the URL carries its own signature, and the token
// must not reach another host. Any non-2xx answer is a plain ErrAPI that
// keeps the status and drops the body, and a failure while reading the
// content wraps ErrNetwork.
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
		// Not checkStatus: the storage host is not the Digisac API, so a
		// 401 or 404 is neither a rejected token nor a missing resource.
		// Its body is dropped, as object stores echo the signature in it.
		return nil, errors.Join(fmt.Errorf("GET %s: %w: %s", shown, ErrAPI, resp.Status), resp.Body.Close())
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
	if err != nil && !errors.Is(err, io.EOF) {
		return n, fmt.Errorf("%w: read file: %w", ErrNetwork, err)
	}
	return n, err //nolint:wrapcheck // io.EOF must reach io.Copy unwrapped
}
