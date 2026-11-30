package testutil

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalOnlyTransportRefusesOtherHosts(t *testing.T) {
	client := &http.Client{Transport: LocalOnlyTransport{}}
	for _, url := range []string{
		"https://example.digisac.io/api/v1/me",
		"http://localhost:8080/api/v1/me",
		"http://[::1]:8080/api/v1/me",
	} {
		t.Run(url, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Do(req)
			if err == nil {
				_ = resp.Body.Close()
				t.Fatalf("GET %s succeeded, want it refused", url)
			}
		})
	}
}

func TestLocalOnlyTransportAllowsLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: LocalOnlyTransport{}}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", srv.URL, err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
}

func TestGuardDefaultTransportRefusesOtherHosts(t *testing.T) {
	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })
	http.DefaultTransport = failTransport{t}
	GuardDefaultTransport()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.digisac.io/api/v1/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("http.DefaultClient reached a non-loopback host, want it refused")
	}
}

// failTransport fails the test if a request ever reaches it.
type failTransport struct{ t *testing.T }

func (f failTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	f.t.Errorf("request to %s reached the unguarded transport", req.URL)
	return nil, errors.New("unguarded transport")
}
