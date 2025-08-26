package user

import "github.com/pkg/errors"

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
}

var (
	ErrAlreadyRegistered = errors.New("already exists")
	ErrUserNotFound      = errors.New("user not found")
	ErrWrongPassword     = errors.New("invalid password")
)

type UserRepo interface {
	// CreateUser creates new user and fills userID in user.
	CreateUser(*User) error

	// Authorize fills userID in user if login-password valid and returns error otherwise.
	Authorize(*User) error
}
