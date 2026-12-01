package digisac_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

const mePath = "/api/v1/me"

// isolate points XDG_CONFIG_HOME at a temp dir and empties DIGISAC_URL and
// DIGISAC_TOKEN, so a test never reads the saved login or the shell's
// credentials. Tests that call it must not use t.Parallel.
func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIGISAC_URL", "")
	t.Setenv("DIGISAC_TOKEN", "")
}

// newClient returns a client for the server at baseURL, authenticated with
// the fake's token, writing its trace to debug (nil for none).
func newClient(t *testing.T, baseURL string, debug io.Writer) *digisac.Client {
	t.Helper()
	isolate(t)
	return digisac.New(baseURL, testutil.FakeToken, debug)
}

func TestMeDecodesTheUserAndIgnoresUnknownKeys(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{
		mePath: {"": `{"id":"u1","name":"Ada Lovelace","email":"ada@example.com","extra":{"nested":true}}`},
	})

	got, err := newClient(t, srv.URL, nil).Me(context.Background())
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	want := digisac.User{ID: "u1", Name: "Ada Lovelace", Email: "ada@example.com"}
	if got != want {
		t.Errorf("Me = %+v, want %+v", got, want)
	}
}

// statusServer answers every request with status and body.
func statusServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestErrorSentinels(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		want    []error
		notWant []error
		inMsg   []string
	}{
		{
			name: "404 is not found", status: http.StatusNotFound, body: `{"message":"Contact not found"}`,
			want: []error{digisac.ErrNotFound, digisac.ErrAPI}, notWant: []error{digisac.ErrUnauthorized},
			inMsg: []string{"404", "Contact not found"},
		},
		{
			name: "401 is unauthorized", status: http.StatusUnauthorized, body: `{"message":"invalid token"}`,
			want: []error{digisac.ErrUnauthorized, digisac.ErrAPI}, notWant: []error{digisac.ErrNotFound},
			inMsg: []string{"401", "invalid token"},
		},
		{
			name: "429 is an API error", status: http.StatusTooManyRequests, body: `{"message":"slow down"}`,
			want: []error{digisac.ErrAPI}, notWant: []error{digisac.ErrNotFound, digisac.ErrUnauthorized},
			inMsg: []string{"429", "slow down"},
		},
		{
			name: "500 with a non-JSON body is an API error", status: http.StatusInternalServerError, body: `upstream exploded`,
			want: []error{digisac.ErrAPI}, notWant: []error{digisac.ErrUnexpectedResponse},
			inMsg: []string{"500", "upstream exploded"},
		},
		{
			name: "a body that does not decode is an unexpected response", status: http.StatusOK, body: `{"id":`,
			want: []error{digisac.ErrUnexpectedResponse}, notWant: []error{digisac.ErrAPI},
		},
		{
			name: "a body of the wrong shape is an unexpected response", status: http.StatusOK, body: `["u1"]`,
			want: []error{digisac.ErrUnexpectedResponse}, notWant: []error{digisac.ErrAPI},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := statusServer(t, c.status, c.body)

			_, err := newClient(t, srv.URL, nil).Me(context.Background())
			for _, w := range c.want {
				if !errors.Is(err, w) {
					t.Errorf("err = %v, want it to wrap %v", err, w)
				}
			}
			for _, nw := range c.notWant {
				if errors.Is(err, nw) {
					t.Errorf("err = %v, want it not to wrap %v", err, nw)
				}
			}
			for _, s := range c.inMsg {
				if err == nil || !strings.Contains(err.Error(), s) {
					t.Errorf("err = %v, want it to contain %q", err, s)
				}
			}
		})
	}
}

func TestNoResponseIsANetworkError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	_, err := newClient(t, url, nil).Me(context.Background())
	if !errors.Is(err, digisac.ErrNetwork) {
		t.Errorf("err = %v, want it to wrap ErrNetwork", err)
	}
	if errors.Is(err, digisac.ErrAPI) {
		t.Errorf("err = %v, want it not to wrap ErrAPI", err)
	}
}

func TestDebugTracesRequestAndResponseWithTheTokenMasked(t *testing.T) {
	body := `{"id":"u1","name":"Ada Lovelace","email":"ada@example.com"}`
	srv := testutil.NewFakeDigisac(t, testutil.Routes{mePath: {"": body}})
	var debug bytes.Buffer

	if _, err := newClient(t, srv.URL, &debug).Me(context.Background()); err != nil {
		t.Fatalf("Me: %v", err)
	}
	trace := debug.String()
	for _, want := range []string{
		"GET " + srv.URL + mePath,
		"Authorization: Bearer ***",
		"200 OK",
		body,
	} {
		if !strings.Contains(trace, want) {
			t.Errorf("trace = %q, want it to contain %q", trace, want)
		}
	}
	if strings.Contains(trace, testutil.FakeToken) {
		t.Errorf("trace = %q, want the token masked", trace)
	}
}

func TestDebugTracesAnErrorResponse(t *testing.T) {
	srv := statusServer(t, http.StatusNotFound, `{"message":"gone"}`)
	var debug bytes.Buffer

	_, err := newClient(t, srv.URL, &debug).Me(context.Background())
	if !errors.Is(err, digisac.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if trace := debug.String(); !strings.Contains(trace, "404 Not Found") || !strings.Contains(trace, `{"message":"gone"}`) {
		t.Errorf("trace = %q, want the 404 status and body", trace)
	}
}

func TestListContactsFetchesOnePage(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{
		"/api/v1/contacts": {"2": `{"data":[{"id":"c1","name":"Ada Lovelace","serviceId":"s1","data":{"number":"5511999990001"},"extra":true}],"total":11,"lastPage":2}`},
	})

	page, err := newClient(t, srv.URL, nil).ListContacts(context.Background(), digisac.ListContactsParams{PageParams: digisac.PageParams{Page: 2, PerPage: 10}})
	if err != nil {
		t.Fatalf("ListContacts: %v", err)
	}
	if last, _ := page.LastPage.Get(); last != 2 {
		t.Errorf("lastPage = %d, want 2", last)
	}
	got := page.Data
	if len(got) != 1 || got[0].ID.Value() != "c1" || got[0].Name.Value() != "Ada Lovelace" || got[0].ServiceID.Value() != "s1" || got[0].Data.Value().Number.Value() != "5511999990001" {
		t.Errorf("contacts = %+v, want c1 Ada Lovelace s1 5511999990001", got)
	}
	if q := srv.RequestedQueries("/api/v1/contacts"); len(q) != 1 || q[0].Get("perPage") != "10" {
		t.Errorf("queries = %v, want one with perPage=10", q)
	}
}

// The signed URL's query is its signature: the trace leaves it out, and it
// never sends the token nor traces the File's bytes.
func TestDownloadFileTracesTheRequestWithoutTheSignature(t *testing.T) {
	files := testutil.NewFakeFileServer(t, "JPEG bytes")
	var debug bytes.Buffer

	body, err := newClient(t, "http://127.0.0.1:1", &debug).DownloadFile(context.Background(), files.SignedURL())
	if err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}
	defer body.Close()
	if got, _ := io.ReadAll(body); string(got) != "JPEG bytes" { //nolint:errcheck // the content check covers a failed read
		t.Errorf("content = %q, want %q", got, "JPEG bytes")
	}
	trace := debug.String()
	if want := "> GET " + files.URL + "/files/f1.bin?***\n< 200 OK\n"; trace != want {
		t.Errorf("trace = %q, want %q", trace, want)
	}
	if auths := files.Authorizations(); len(auths) != 1 || auths[0] != "" {
		t.Errorf("Authorization headers = %q, want one request without one", auths)
	}
}

func TestDownloadFileWithNoResponseIsANetworkErrorWithoutTheSignature(t *testing.T) {
	files := testutil.NewFakeFileServer(t, "x")
	signed := files.SignedURL()
	files.Close()

	_, err := newClient(t, "http://127.0.0.1:1", nil).DownloadFile(context.Background(), signed)
	if !errors.Is(err, digisac.ErrNetwork) {
		t.Fatalf("err = %v, want ErrNetwork", err)
	}
	if strings.Contains(err.Error(), "signature=") {
		t.Errorf("err = %q, shows the signature", err)
	}
}

// A non-2xx from the storage host is a plain API error: it never says the
// Digisac token was rejected or a resource is missing, since the token was
// never sent. Its body is dropped, as object stores echo the signature in
// it; the status stays.
func TestDownloadFileRefusedIsAPlainAPIErrorWithoutTheBody(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			srv := statusServer(t, status, `<Error><SignatureProvided>sig_secret</SignatureProvided></Error>`)

			_, err := newClient(t, "http://127.0.0.1:1", nil).DownloadFile(context.Background(), srv.URL+"/f1.bin?signature=sig_secret")
			if !errors.Is(err, digisac.ErrAPI) {
				t.Fatalf("err = %v, want ErrAPI", err)
			}
			if errors.Is(err, digisac.ErrUnauthorized) || errors.Is(err, digisac.ErrNotFound) {
				t.Errorf("err = %v, want neither ErrUnauthorized nor ErrNotFound", err)
			}
			if !strings.Contains(err.Error(), http.StatusText(status)) {
				t.Errorf("err = %q, want the status", err)
			}
			if strings.Contains(err.Error(), "sig_secret") || strings.Contains(err.Error(), "SignatureProvided") {
				t.Errorf("err = %q, echoes the storage body", err)
			}
		})
	}
}
