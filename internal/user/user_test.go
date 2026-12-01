package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
	"github.com/mguilarducci/mf-digisac/internal/user"
)

const mePath = "/api/v1/me"

// newService returns a user service backed by a real client, sending token,
// for a fake API that answers GET /me with body. It points XDG_CONFIG_HOME at
// a temp dir and empties DIGISAC_URL and DIGISAC_TOKEN; tests that call it
// must not use t.Parallel.
func newService(t *testing.T, token, body string) user.Service {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIGISAC_URL", "")
	t.Setenv("DIGISAC_TOKEN", "")
	srv := testutil.NewFakeDigisac(t, testutil.Routes{mePath: {"": body}})
	return user.NewService(digisac.New(srv.URL, token, nil))
}

func TestMeReturnsTheUserModel(t *testing.T) {
	svc := newService(t, testutil.FakeToken, `{"id":"u1","name":"Ada Lovelace","email":"ada@example.com","accountId":"a1","isSuperAdmin":false}`)

	got, err := svc.Me(context.Background())
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	want := user.User{ID: "u1", Name: "Ada Lovelace", Email: "ada@example.com"}
	if got != want {
		t.Errorf("Me = %+v, want %+v", got, want)
	}
}

func TestMeWithoutAnIDIsAnUnexpectedResponse(t *testing.T) {
	svc := newService(t, testutil.FakeToken, `{"name":"Ada Lovelace","email":"ada@example.com"}`)

	_, err := svc.Me(context.Background())
	if !errors.Is(err, digisac.ErrUnexpectedResponse) {
		t.Errorf("err = %v, want it to wrap ErrUnexpectedResponse", err)
	}
}

func TestMePassesTheClientSentinelsThrough(t *testing.T) {
	svc := newService(t, "tok_wrong", `{"id":"u1"}`)

	_, err := svc.Me(context.Background())
	if !errors.Is(err, digisac.ErrUnauthorized) {
		t.Errorf("err = %v, want it to wrap ErrUnauthorized", err)
	}
}
