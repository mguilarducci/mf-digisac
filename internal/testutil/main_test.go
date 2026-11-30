package testutil

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	GuardDefaultTransport()
	os.Exit(m.Run())
}
