package activity_test

import (
	"os"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

func TestMain(m *testing.M) {
	testutil.GuardDefaultTransport()
	os.Exit(m.Run())
}
