package testutil

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
)

// FakeToken is the only token the fake Digisac API accepts.
const FakeToken = "tok_abcdefghijklmnop"

// Routes maps each path of the fake API to its responses, keyed by the page
// query parameter; a request without one is answered from the "" key.
type Routes map[string]map[string]string

// FakeServer is a fake Digisac API serving Routes. It records the query of
// every request it answers, per path, and the escaped path of every request
// it gets.
type FakeServer struct {
	*httptest.Server

	routes Routes

	mu      sync.Mutex
	queries map[string][]url.Values
	paths   []string
}

// RequestedPaths returns the path of every request served so far, as it was
// sent (escaped, without the query), in order, including those answered 401
// or 404.
func (f *FakeServer) RequestedPaths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

// RequestedQueries returns the queries (where, order, include, page,
// perPage…) of the requests to path served so far, in order.
func (f *FakeServer) RequestedQueries(path string) []url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]url.Values(nil), f.queries[path]...)
}

// PageNumbers returns the page parameter of each query, in order.
func PageNumbers(queries []url.Values) []string {
	pages := make([]string, len(queries))
	for i, q := range queries {
		pages[i] = q.Get("page")
	}
	return pages
}

// NewFakeDigisac serves the union of routes, each path in a later Routes
// replacing the same path in an earlier one. Requests without
// "Authorization: Bearer <FakeToken>" get 401; an unknown path or page gets
// 404. The server closes when the test ends.
func NewFakeDigisac(t *testing.T, routes ...Routes) *FakeServer {
	t.Helper()
	f := &FakeServer{routes: Routes{}, queries: map[string][]url.Values{}}
	for _, r := range routes {
		for path, pages := range r {
			f.routes[path] = pages
		}
	}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.paths = append(f.paths, r.URL.EscapedPath())
		f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+FakeToken {
			http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		pages, ok := f.routes[r.URL.Path]
		if !ok || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		f.mu.Lock()
		f.queries[r.URL.Path] = append(f.queries[r.URL.Path], q)
		f.mu.Unlock()
		body, ok := pages[q.Get("page")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// fileSignature is the only signature the fake storage host accepts.
const fileSignature = "sig_abcdefgh"

// FileServer is a fake storage host serving one File at its signed URL, as
// the URL of a Message's file include points to. It records the
// Authorization header of every request it gets.
type FileServer struct {
	*httptest.Server

	mu    sync.Mutex
	auths []string
}

// NewFakeFileServer serves content at SignedURL. A request without the
// URL's signature gets 403. The server closes when the test ends.
func NewFakeFileServer(t *testing.T, content string) *FileServer {
	t.Helper()
	f := &FileServer{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.auths = append(f.auths, r.Header.Get("Authorization"))
		f.mu.Unlock()
		if r.Method != http.MethodGet || r.URL.Query().Get("signature") != fileSignature {
			http.Error(w, "signature does not match", http.StatusForbidden)
			return
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// SignedURL is the URL the fake API returns as a File's url.
func (f *FileServer) SignedURL() string {
	return f.URL + "/files/f1.bin?signature=" + fileSignature
}

// Authorizations returns the Authorization header of each request served so
// far, in order; "" for a request without one.
func (f *FileServer) Authorizations() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.auths...)
}
