package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

// run builds a fresh root command, executes it with argv and stdin, and
// returns what it wrote to stdout and stderr plus the returned error. It points
// XDG_CONFIG_HOME at a temp dir and empties DIGISAC_URL, DIGISAC_TOKEN,
// DIGISAC_DEBUG and MF_PLUGIN_NAME, then applies env on top. Callers must not use t.Parallel.
func run(t *testing.T, env map[string]string, stdin string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	isolate(t, env)

	var out, errOut bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetArgs(args)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

// isolate points XDG_CONFIG_HOME at a temp dir and empties DIGISAC_URL,
// DIGISAC_TOKEN, MF_PLUGIN_NAME and DIGISAC_DEBUG, then applies env on top, so
// a command never reads the saved login or the shell's environment. Callers
// must not use t.Parallel.
func isolate(t *testing.T, env map[string]string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIGISAC_URL", "")
	t.Setenv("DIGISAC_TOKEN", "")
	t.Setenv("MF_PLUGIN_NAME", "")
	t.Setenv("DIGISAC_DEBUG", "")
	for k, v := range env {
		t.Setenv(k, v)
	}
}

const mePath = "/api/v1/me"

// meBody is the fake API's /me object. Beyond the three fields the CLI
// prints, it carries fields that must never reach stdout.
const meBody = `{"id":"u1","name":"Ada Lovelace","email":"ada@example.com",` +
	`"accountId":"acc_should_not_print","isSuperAdmin":true,"permissions":["x_should_not_print"],` +
	`"password":"pw_should_not_print","accessToken":"secret_should_not_print"}`

// defaultRoutes are the endpoints the fake API serves. Adding an endpoint is
// one entry here.
var defaultRoutes = testutil.Routes{
	mePath: {"": meBody},
}

// fakeDigisac serves defaultRoutes.
func fakeDigisac(t *testing.T) *testutil.FakeServer {
	t.Helper()
	return testutil.NewFakeDigisac(t, defaultRoutes)
}

// envCredentials points DIGISAC_URL and DIGISAC_TOKEN at srv.
func envCredentials(srv *testutil.FakeServer) map[string]string {
	return map[string]string{"DIGISAC_URL": srv.URL + "/api/v1", "DIGISAC_TOKEN": testutil.FakeToken}
}
