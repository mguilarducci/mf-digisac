package digisac_test

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestListMessagesQueriesOneContactAndToleratesANonStringText(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{
		"/api/v1/messages": {"1": `{"data":[` +
			`{"id":"m1","timestamp":"2026-11-20T10:00:00.000Z","isFromMe":true,"isFromBot":false,"type":"chat","text":"Hello"},` +
			`{"id":"m2","timestamp":"2026-11-20T10:05:00.000Z","type":"image","text":{"odd":1}}` +
			`],"total":2,"lastPage":1}`},
	})

	got, err := newClient(t, srv.URL, nil).ListMessages(context.Background(), digisac.ListMessagesParams{
		PageParams: digisac.PageParams{Page: 1, PerPage: 2}, ContactID: "c1",
	})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	want := []digisac.Message{
		{ID: "m1", Timestamp: "2026-11-20T10:00:00.000Z", IsFromMe: true, Type: "chat", Text: "Hello"},
		{ID: "m2", Timestamp: "2026-11-20T10:05:00.000Z", Type: "image", Text: ""},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("messages = %+v, want %+v", got, want)
	}
	q := srv.RequestedQueries("/api/v1/messages")
	if len(q) != 1 {
		t.Fatalf("queries = %v, want one", q)
	}
	for key, want := range map[string]string{
		"where[contactId]": "c1",
		"order[0][0]":      "timestamp",
		"order[0][1]":      "DESC",
		"page":             "1",
		"perPage":          "2",
	} {
		if got := q[0].Get(key); got != want {
			t.Errorf("query %s = %q, want %q", key, got, want)
		}
	}
}

func TestARedirectIsAnAPIErrorNotFollowed(t *testing.T) {
	followed := false
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})
	mux.HandleFunc("/elsewhere", func(w http.ResponseWriter, _ *http.Request) {
		followed = true
		if _, err := w.Write([]byte(`{"id":"u1","name":"Ada Lovelace","email":"ada@example.com"}`)); err != nil {
			t.Error(err)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	var debug bytes.Buffer

	_, err := newClient(t, srv.URL, &debug).Me(context.Background())
	if !errors.Is(err, digisac.ErrAPI) || !strings.Contains(err.Error(), "302") {
		t.Errorf("err = %v, want an API error naming 302", err)
	}
	if followed {
		t.Error("the client followed the redirect")
	}
	if !strings.Contains(debug.String(), "302 Found") {
		t.Errorf("trace = %q, want the 302 response", debug.String())
	}
}

// truncatedServer answers with status and a body shorter than its
// Content-Length, so reading the body fails after the status arrived.
func truncatedServer(t *testing.T, status int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(status)
		// The client hangs up on the short body, so this write may fail.
		_, _ = w.Write([]byte(`{"message":`)) //nolint:errcheck // the error is the point of the fixture
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAnInterruptedErrorBodyKeepsItsStatus(t *testing.T) {
	for _, c := range []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, digisac.ErrNotFound},
		{http.StatusUnauthorized, digisac.ErrUnauthorized},
		{http.StatusInternalServerError, digisac.ErrAPI},
	} {
		t.Run(http.StatusText(c.status), func(t *testing.T) {
			_, err := newClient(t, truncatedServer(t, c.status).URL, nil).Me(context.Background())
			if !errors.Is(err, c.want) || !errors.Is(err, digisac.ErrAPI) {
				t.Errorf("err = %v, want it to wrap %v and ErrAPI", err, c.want)
			}
			if errors.Is(err, digisac.ErrNetwork) {
				t.Errorf("err = %v, want it not to wrap ErrNetwork", err)
			}
			if !strings.Contains(err.Error(), "read response") {
				t.Errorf("err = %v, want the read failure as context", err)
			}
		})
	}
}

func TestAnInterruptedSuccessBodyIsANetworkError(t *testing.T) {
	_, err := newClient(t, truncatedServer(t, http.StatusOK).URL, nil).Me(context.Background())
	if !errors.Is(err, digisac.ErrNetwork) {
		t.Errorf("err = %v, want ErrNetwork", err)
	}
}

func TestTheTraceRedactsATokenTheResponseEchoes(t *testing.T) {
	srv := statusServer(t, http.StatusUnauthorized, `{"message":"bad token `+testutil.FakeToken+`"}`)
	var debug bytes.Buffer

	if _, err := newClient(t, srv.URL, &debug).Me(context.Background()); !errors.Is(err, digisac.ErrUnauthorized) {
		t.Fatalf("err = %v, want ErrUnauthorized", err)
	}
	if trace := debug.String(); strings.Contains(trace, testutil.FakeToken) || !strings.Contains(trace, "bad token ***") {
		t.Errorf("trace = %q, want the echoed token redacted", trace)
	}
}

func TestAPIErrorMessagesEscapeControlCharacters(t *testing.T) {
	srv := statusServer(t, http.StatusBadRequest, `{"message":"bad\nforged line\u001b[31m"}`)

	_, err := newClient(t, srv.URL, nil).Me(context.Background())
	if err == nil {
		t.Fatal("err = nil, want an API error")
	}
	msg := err.Error()
	if strings.ContainsAny(msg, "\n\x1b") {
		t.Errorf("err = %q, want no raw control characters", msg)
	}
	if !strings.Contains(msg, `bad\nforged line\x1b[31m`) {
		t.Errorf("err = %q, want the control characters escaped", msg)
	}
}

func TestAListIgnoresTheTypeOfItsTotals(t *testing.T) {
	srv := testutil.NewFakeDigisac(t, testutil.Routes{
		"/api/v1/contacts": {"1": `{"data":[{"id":"c1","name":"Ada","serviceId":"s1","data":{"number":"1"}}],"total":"3","lastPage":"many"}`},
	})

	got, err := newClient(t, srv.URL, nil).ListContacts(context.Background(), digisac.ListContactsParams{PageParams: digisac.PageParams{Page: 1, PerPage: 1}})
	if err != nil || len(got.Data) != 1 || got.Data[0].ID.Value() != "c1" {
		t.Errorf("ListContacts = %+v, %v, want c1", got, err)
	}
}

func TestDecodingAMessageAgainResetsAnUnusableText(t *testing.T) {
	var m digisac.Message
	if err := json.Unmarshal([]byte(`{"id":"m1","text":"Hello"}`), &m); err != nil {
		t.Fatal(err)
	}
	for _, again := range []string{`{"id":"m2"}`, `{"id":"m2","text":{"odd":1}}`} {
		m2 := m
		if err := json.Unmarshal([]byte(again), &m2); err != nil {
			t.Fatal(err)
		}
		if m2.Text != "" {
			t.Errorf("decode %s over a message with text: Text = %q, want empty", again, m2.Text)
		}
	}
}

// --search can hold a phone number or an e-mail: errors, which reach stderr
// without DIGISAC_DEBUG, show the query's keys but never its values.
func TestListErrorsLeaveTheQueryValuesOut(t *testing.T) {
	const secret = "maria@example.com"
	params := digisac.ListContactsParams{PageParams: digisac.PageParams{Page: 1, PerPage: 15}, Search: secret, ServiceID: "s-secret"}
	failing := statusServer(t, http.StatusInternalServerError, `{"message":"boom"}`)
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	undecodable := statusServer(t, http.StatusOK, `{"data":`)
	for name, url := range map[string]string{"api error": failing.URL, "no response": closed.URL, "bad body": undecodable.URL} {
		_, err := newClient(t, url, nil).ListContacts(context.Background(), params)
		if err == nil {
			t.Fatalf("%s: err = nil, want an error", name)
		}
		if msg := err.Error(); strings.Contains(msg, "maria") || strings.Contains(msg, "s-secret") || !strings.Contains(msg, "where[serviceId]=***") {
			t.Errorf("%s: err = %q, want the query's keys with its values as ***", name, msg)
		}
	}
}

func TestAListResponseWithoutADataArrayIsUnexpected(t *testing.T) {
	for _, body := range []string{`{}`, `{"data":null}`, `{"lastPage":1}`} {
		srv := statusServer(t, http.StatusOK, body)
		_, err := newClient(t, srv.URL, nil).ListContacts(context.Background(), digisac.ListContactsParams{PageParams: digisac.PageParams{Page: 1, PerPage: 15}})
		if !errors.Is(err, digisac.ErrUnexpectedResponse) {
			t.Errorf("%s: err = %v, want ErrUnexpectedResponse", body, err)
		}
	}
	srv := statusServer(t, http.StatusOK, `{"data":[]}`)
	if _, err := newClient(t, srv.URL, nil).ListContacts(context.Background(), digisac.ListContactsParams{PageParams: digisac.PageParams{Page: 1, PerPage: 15}}); err != nil {
		t.Errorf(`{"data":[]}: err = %v, want an empty page`, err)
	}
}
