// Package testutil holds the test helpers shared across packages: the fake
// Digisac server and the transport that keeps tests off the network. Only
// _test.go files may import it.
package testutil

import (
	"errors"
	"fmt"
	"net/http"
)

// loopback is the only host a test may reach; httptest servers listen on it.
const loopback = "127.0.0.1"

// errRefused is the error LocalOnlyTransport returns for any host but
// 127.0.0.1, before it dials.
var errRefused = errors.New("testutil: request refused: tests may only reach " + loopback)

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
		return nil, fmt.Errorf("%w: host %q", errRefused, host)
	}
	return baseTransport.RoundTrip(req) //nolint:wrapcheck // a RoundTripper passes the standard transport's error through unchanged
}

// GuardDefaultTransport replaces http.DefaultTransport with
// LocalOnlyTransport. Call it from the TestMain of every package that does
// HTTP:
//
//	func TestMain(m *testing.M) {
//		testutil.GuardDefaultTransport()
//		os.Exit(m.Run())
//	}
func GuardDefaultTransport() {
	http.DefaultTransport = LocalOnlyTransport{}
}
