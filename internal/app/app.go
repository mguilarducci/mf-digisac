// Package app is the top-level wiring: it builds the Digisac client and the
// domain services from credentials and a debug writer, so no command builds
// a client.
package app

import (
	"io"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/auth"
	"github.com/mguilarducci/mf-digisac/internal/contact"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/user"
)

// App holds the domain services a command calls.
type App struct {
	Contacts   contact.Service
	Activities activity.Service
	Users      user.Service
}

// New builds the client for creds and the services on top of it. A non-nil
// debug writer receives a trace of each API request and response body.
func New(creds auth.Credentials, debug io.Writer) App {
	client := digisac.New(creds.URL, creds.Token, debug)
	return App{
		Contacts:   contact.NewService(client),
		Activities: activity.NewService(client),
		Users:      user.NewService(client),
	}
}
