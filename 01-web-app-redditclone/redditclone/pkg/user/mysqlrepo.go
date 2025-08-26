package user

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"golang.org/x/crypto/bcrypt"
)

type UserMySQLRepository struct {
	db *sql.DB
}

func MakeMySQLRepository(db *sql.DB) *UserMySQLRepository {
	return &UserMySQLRepository{db: db}
}

// CreateUser creates new user and fills userID in user.
func (repo *UserMySQLRepository) CreateUser(u *User) error {
	var count int

	err := repo.db.QueryRow(
		"SELECT COUNT(*) FROM users WHERE username=?",
		u.Username,
	).Scan(&count)

	if err != nil {
		return errors.Wrap(err, "repo.db.QueryRow")
	}
	if count > 0 {
		return ErrAlreadyRegistered
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.Wrap(err, "bcrypt.GenerateFromPassword")
	}

	u.Password = string(hash)
	u.ID = uuid.New().String()

	_, err = repo.db.Exec(
		"INSERT INTO users(id, username, password) VALUES (?, ?, ?)",
		u.ID, u.Username, u.Password,
	)

	if err != nil {
		return errors.Wrap(err, "repo.db.Exec")
	}

	u.Password = ""
	return nil
}

// Authorize fills userID in user if login-password valid and returns error otherwise.
func (repo *UserMySQLRepository) Authorize(u *User) error {
	if u == nil {
		return ErrUserNotFound
	}

	var storedID, storedPassword string
	err := repo.db.QueryRow(
		"SELECT id, password FROM users WHERE username=?",
		u.Username,
	).Scan(&storedID, &storedPassword)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrUserNotFound
	case err != nil:
		return errors.Wrap(err, "repo.db.QueryRow")
	}

	if bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(u.Password)) != nil {
		return ErrWrongPassword
	}

	u.ID = storedID
	u.Password = ""
	return nil
}
