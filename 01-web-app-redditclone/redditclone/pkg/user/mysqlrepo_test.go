package user

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

const (
	username = "testuser"
	password = "password"
)

func TestUserMySQLRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()
	repo := MakeMySQLRepository(db)

	testCreateUser(t, mock, repo)
	testCreateUserErrors(t, mock, repo)

	testAuthorize(t, mock, repo)
	testAuthorizeErrors(t, mock, repo)
}

func testCreateUser(t *testing.T, mock sqlmock.Sqlmock, repo *UserMySQLRepository) {
	// Just create new user
	mock.ExpectQuery("SELECT COUNT").
		WithArgs(username).WillReturnRows(
		sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectExec("INSERT INTO users").
		WithArgs(sqlmock.AnyArg(), username, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	u := &User{Username: username, Password: password}
	err := repo.CreateUser(u)
	assert.NoError(t, err)
	assert.NotEqual(t, "", u.ID)
	assert.Equal(t, "", u.Password)

	// Try to create this user again
	mock.ExpectQuery("SELECT COUNT").
		WithArgs(username).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	err = repo.CreateUser(&User{Username: username, Password: password})
	assert.ErrorIs(t, err, ErrAlreadyRegistered)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func testCreateUserErrors(t *testing.T, mock sqlmock.Sqlmock, repo *UserMySQLRepository) {
	// SQL returns error on SELECT
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("testuser").
		WillReturnError(sqlmock.ErrCancelled)

	err := repo.CreateUser(&User{Username: username, Password: password})
	assert.ErrorIs(t, err, sqlmock.ErrCancelled)

	// SQL returns error on INSERT
	mock.ExpectQuery("SELECT COUNT").
		WithArgs(username).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectExec("INSERT INTO users").
		WithArgs(sqlmock.AnyArg(), username, sqlmock.AnyArg()).
		WillReturnError(sqlmock.ErrCancelled)

	err = repo.CreateUser(&User{Username: username, Password: password})
	assert.ErrorIs(t, err, sqlmock.ErrCancelled)

	// Too long password, bcrypt returns error
	mock.ExpectQuery("SELECT COUNT").
		WithArgs(username).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	err = repo.CreateUser(&User{Username: username, Password: strings.Repeat("abc", 100)})
	assert.ErrorIs(t, err, bcrypt.ErrPasswordTooLong)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func testAuthorize(t *testing.T, mock sqlmock.Sqlmock, repo *UserMySQLRepository) {
	userID := uuid.New().String()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	assert.NoError(t, err)

	// Try to authorize with valid password
	mock.ExpectQuery("SELECT id, password FROM users").
		WithArgs(username).
		WillReturnRows(sqlmock.NewRows([]string{"id", "password"}).AddRow(userID, hash))

	u := &User{ID: userID, Username: username, Password: password}
	err = repo.Authorize(u)
	assert.NoError(t, err)
	assert.Equal(t, u.ID, userID)
	assert.Equal(t, u.Password, "")

	// Try to authorize with wrong password
	mock.ExpectQuery("SELECT id, password FROM users").
		WithArgs(username).
		WillReturnRows(sqlmock.NewRows([]string{"id", "password"}).AddRow(userID, hash))

	err = repo.Authorize(&User{Username: username, Password: password + "wrong"})
	assert.ErrorIs(t, err, ErrWrongPassword)

	// Try to authorize with non-existent user
	mock.ExpectQuery("SELECT id, password FROM users").
		WithArgs("wrong").
		WillReturnError(sql.ErrNoRows)

	err = repo.Authorize(&User{Username: "wrong", Password: password})
	assert.ErrorIs(t, err, ErrUserNotFound)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func testAuthorizeErrors(t *testing.T, mock sqlmock.Sqlmock, repo *UserMySQLRepository) {

	// Try to authorize nil user
	err := repo.Authorize(nil)
	assert.ErrorIs(t, err, ErrUserNotFound)

	assert.NoError(t, mock.ExpectationsWereMet())

	// SQL returns error on SELECT
	mock.ExpectQuery("SELECT id, password FROM users").
		WithArgs(username).
		WillReturnError(sqlmock.ErrCancelled)

	err = repo.Authorize(&User{Username: username, Password: password})
	assert.ErrorIs(t, err, sqlmock.ErrCancelled)

	assert.NoError(t, mock.ExpectationsWereMet())
}
