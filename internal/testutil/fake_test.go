package testutil

import (
	"io"
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

func get(t *testing.T, rawURL, token string) (status int, body string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Transport: LocalOnlyTransport{}}).Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", rawURL, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

func TestFakeDigisacRecordsEachQuery(t *testing.T) {
	srv := NewFakeDigisac(t, Routes{"/api/v1/messages": {"1": `{"data":[]}`, "2": `{"data":[]}`}})

	first := url.Values{
		"where[contactId]": {"c1"},
		"order[0][0]":      {"timestamp"},
		"order[0][1]":      {"DESC"},
		"include[0]":       {"file"},
		"page":             {"1"},
		"perPage":          {"15"},
	}
	second := url.Values{"page": {"2"}, "perPage": {"15"}}
	for _, q := range []url.Values{first, second} {
		if status, _ := get(t, srv.URL+"/api/v1/messages?"+q.Encode(), FakeToken); status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
	}

	if got, want := srv.RequestedQueries("/api/v1/messages"), []url.Values{first, second}; !reflect.DeepEqual(got, want) {
		t.Errorf("queries = %v, want %v", got, want)
	}
	if got := srv.RequestedQueries("/api/v1/contacts"); len(got) != 0 {
		t.Errorf("contacts queries = %v, want none", got)
	}
	if got, want := PageNumbers(srv.RequestedQueries("/api/v1/messages")), []string{"1", "2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("pages = %v, want %v", got, want)
	}
}

func TestFakeDigisacServesThePageAskedFor(t *testing.T) {
	srv := NewFakeDigisac(t, Routes{"/api/v1/me": {"": `{"id":"u1"}`}})

	status, body := get(t, srv.URL+"/api/v1/me", FakeToken)
	if status != http.StatusOK || body != `{"id":"u1"}` {
		t.Errorf("GET /me = %d %q, want 200 {\"id\":\"u1\"}", status, body)
	}
}

func TestFakeDigisacLaterRoutesReplaceEarlierOnes(t *testing.T) {
	srv := NewFakeDigisac(t,
		Routes{"/api/v1/me": {"": `{"id":"u1"}`, "2": `{"id":"u1-page-2"}`}},
		Routes{"/api/v1/me": {"": `{"id":"u2"}`}},
	)

	if _, body := get(t, srv.URL+"/api/v1/me", FakeToken); body != `{"id":"u2"}` {
		t.Errorf("body = %q, want the overriding route", body)
	}
	// The later route replaces the whole path, so the earlier route's page 2
	// is gone, not merged in.
	if status, _ := get(t, srv.URL+"/api/v1/me?page=2", FakeToken); status != http.StatusNotFound {
		t.Errorf("GET page 2 = %d, want 404", status)
	}
}

func TestFakeDigisacRejectsOtherTokens(t *testing.T) {
	srv := NewFakeDigisac(t, Routes{"/api/v1/me": {"": `{}`}})

	if status, _ := get(t, srv.URL+"/api/v1/me", "tok_wrong"); status != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", status)
	}
}

func TestFakeDigisacUnknownPathOrPageIsNotFound(t *testing.T) {
	srv := NewFakeDigisac(t, Routes{"/api/v1/contacts": {"1": `{"data":[]}`}})

	for _, path := range []string{"/api/v1/nope", "/api/v1/contacts?page=9"} {
		if status, _ := get(t, srv.URL+path, FakeToken); status != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, status)
		}
	}
}

func TestFakeDigisacRecordsTheEscapedPathOfEveryRequest(t *testing.T) {
	srv := NewFakeDigisac(t, Routes{"/api/v1/me": {"": `{}`}})

	for _, path := range []string{"/api/v1/me", "/api/v1/messages/a%2Fb", "/api/v1/messages/%2E%2E?x=1"} {
		get(t, srv.URL+path, FakeToken)
	}

	want := []string{"/api/v1/me", "/api/v1/messages/a%2Fb", "/api/v1/messages/%2E%2E"}
	if got := srv.RequestedPaths(); !reflect.DeepEqual(got, want) {
		t.Errorf("paths = %q, want %q", got, want)
	}
}
