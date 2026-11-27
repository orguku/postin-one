// Package platform is the contract every publishing target implements. Code
// outside the implementations never branches on a platform name.
package platform

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"
)

type Token struct {
	Access, Refresh string
	ExpiresAt       time.Time
}

type Account struct {
	ID, Name, Avatar string
}

// Grant is one account the user gave access to. One authorization can cover
// several, each with its own token.
type Grant struct {
	Token   Token
	Account Account
}

// ErrRevoked marks an error that proves the user's access is gone for good, so
// the stored account data must be deleted. Never use it for a doubtful failure.
var ErrRevoked = errors.New("access was revoked")

type Media struct {
	Size     int64
	Duration float64
	Open     func() (File, error)
}

type File interface {
	io.ReaderAt
	io.Closer
}

type Post struct {
	Caption  string
	Settings json.RawMessage
	Media    Media
}

type State int

const (
	// Pending: the platform is still working, or nothing is known yet.
	Pending State = iota
	Published
	// Delivered: handed to the user, who finishes it in the platform's app.
	Delivered
	Failed
)

type Status struct {
	State  State
	Reason string
}

// Rejected is a permanent refusal with a message that is safe to show the user.
// Any other error is treated as temporary.
type Rejected struct{ Reason string }

func (r *Rejected) Error() string { return r.Reason }

type Platform interface {
	Name() string
	AuthURL(state, redirectURI string) string
	Exchange(ctx context.Context, code, redirectURI string) ([]Grant, error)
	Refresh(ctx context.Context, refreshToken string) (Token, error)
	// Revoke withdraws this account's access. It returns an error when the
	// platform has no way to do that for one account.
	Revoke(ctx context.Context, accessToken string) error
	// Account reads the account again, to refresh what is shown and to learn
	// whether access still works.
	Account(ctx context.Context, accessToken string) (Account, error)
	// Options returns the live account information the post form needs.
	Options(ctx context.Context, accessToken string) (json.RawMessage, error)
	// Validate checks a post against the live account options.
	Validate(ctx context.Context, accessToken string, post Post) error

	// Start reserves a publication and sends no content. If its result is lost,
	// calling it again must not be able to produce a duplicate post.
	Start(ctx context.Context, accessToken string, post Post) (ref string, uploadURL string, err error)
	// Upload sends the content of the publication Start reserved. A partial
	// upload must never publish.
	Upload(ctx context.Context, accessToken, uploadURL string, post Post) error
	Status(ctx context.Context, accessToken, ref string) (Status, error)
}
