// Package testutil holds the test helpers shared across packages: the fake
// Digisac server and the transport that keeps tests off the network. Only
// _test.go files may import it.
package testutil

import (
	"fmt"
	"net/http"
)

// loopback is the only host a test may reach; httptest servers listen on it.
const loopback = "127.0.0.1"

// baseTransport is http.DefaultTransport as the process started, captured
// before GuardDefaultTransport replaces it.
var baseTransport = http.DefaultTransport

// LocalOnlyTransport sends requests to 127.0.0.1 through the standard
// transport and refuses every other host, so a test can never reach the live
// Digisac API.
type LocalOnlyTransport struct{}

// RoundTrip refuses req unless its host is 127.0.0.1.
func (LocalOnlyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if host := req.URL.Hostname(); host != loopback {
		return nil, fmt.Errorf("testutil: request to %q refused: tests may only reach %s", host, loopback)
	}
	return baseTransport.RoundTrip(req) //nolint:wrapcheck // a RoundTripper passes the standard transport's error through unchanged
}

// GuardDefaultTransport replaces http.DefaultTransport with LocalOnlyTransport
// and returns a function that restores it. Call it from the TestMain of every
// package that does HTTP:
//
//	func TestMain(m *testing.M) {
//		testutil.GuardDefaultTransport()
//		os.Exit(m.Run())
//	}
func GuardDefaultTransport() (restore func()) {
	prev := http.DefaultTransport
	http.DefaultTransport = LocalOnlyTransport{}
	return func() { http.DefaultTransport = prev }
}
