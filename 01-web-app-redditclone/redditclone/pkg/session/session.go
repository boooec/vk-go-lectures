package session

import (
	"context"
	"redditclone/pkg/user"
	"time"

	"github.com/pkg/errors"
)

var (
	ErrNoAuth = errors.New("no session found")

	SessionExpirationTime = 3 * 24 * time.Hour
)

type SessionsManager interface {
	// CreateSession creates new session for user and returns token.
	CreateSession(u *user.User) (string, error)

	// GetUserBySessionToken returns user authorized by token or ErrNoAuth if token invalid.
	GetUserBySessionToken(tokenString string) (*user.User, error)
}

type contextKey string

const userContextKey contextKey = "user"

func UserFromContext(ctx context.Context) *user.User {
	u, ok := ctx.Value(userContextKey).(*user.User)
	if !ok || u == nil {
		return nil
	}
	return u
}

func ContextWithUser(ctx context.Context, u *user.User) context.Context {
	return context.WithValue(ctx, userContextKey, u)
}
