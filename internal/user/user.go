// Package user is the domain of the current User: the one the API token
// belongs to.
package user

import (
	"context"
	"fmt"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// User is the current User as the CLI prints it. A command nests it as a
// value object, so its JSON names are set here.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Source is what the service needs from the Digisac client.
type Source interface {
	Me(ctx context.Context) (digisac.User, error)
}

// Service reads the current User.
type Service interface {
	// Me returns the User the token belongs to. It returns the client's
	// sentinels as they are, and digisac.ErrUnexpectedResponse when the
	// API's answer has no id.
	Me(ctx context.Context) (User, error)
}

type service struct {
	src Source
}

// NewService returns a Service that reads from src.
func NewService(src Source) Service {
	return &service{src: src}
}

func (s *service) Me(ctx context.Context) (User, error) {
	w, err := s.src.Me(ctx)
	if err != nil {
		return User{}, fmt.Errorf("read current user: %w", err)
	}
	return s.fromWire(w)
}

// fromWire turns the wire user into the model; the id is required.
func (s *service) fromWire(w digisac.User) (User, error) {
	if w.ID == "" {
		return User{}, fmt.Errorf("%w: current user has no id", digisac.ErrUnexpectedResponse)
	}
	return User{ID: w.ID, Name: w.Name, Email: w.Email}, nil
}
