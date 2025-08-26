package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"redditclone/pkg/user"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestHandleRegister(t *testing.T) {
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := UserHandler{
		Logger:      logger.Sugar(),
		UserRepo:    &mockUserRepo{},
		SessManager: &mockSessionsManager{},
	}

	// Valid
	{
		u := &user.User{Username: username, Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleRegister(response, request)

		assert.Equal(t, http.StatusCreated, response.Code)
		var res struct {
			Token string `json:"token"`
		}
		json.Unmarshal(response.Body.Bytes(), &res)
		assert.Equal(t, "from CreateSession", res.Token)
	}

	// Empty request
	{
		jsonReq, _ := json.Marshal("")
		request, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleRegister(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "json.Unmarshal error\n", response.Body.String())
	}

	// CreateUser returns ErrAlreadyRegistered
	{
		u := &user.User{Username: "CreateUser returns ErrAlreadyRegistered", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleRegister(response, request)

		assert.Equal(t, http.StatusUnprocessableEntity, response.Code)
		expected, _ := json.Marshal(ErrorsResponse{Errors: []ErrorResponse{{
			Location: "body",
			Param:    "username",
			Value:    u.Username,
			Msg:      user.ErrAlreadyRegistered.Error()},
		}})
		assert.Equal(t, string(expected)+"\n", response.Body.String())
	}

	// CreateUser returns error
	{
		u := &user.User{Username: "CreateUser returns error", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleRegister(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.CreateUser error\n", response.Body.String())
	}

	// CreateSession returns error
	{
		u := &user.User{Username: "CreateSession returns error", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleRegister(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "session.CreateSession error\n", response.Body.String())
	}
}

func TestHandleLogin(t *testing.T) {
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := UserHandler{
		Logger:      logger.Sugar(),
		UserRepo:    &mockUserRepo{},
		SessManager: &mockSessionsManager{},
	}

	// Valid, user not authorized
	{
		u := &user.User{Username: username, Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		var res struct {
			Token string `json:"token"`
		}
		json.Unmarshal(response.Body.Bytes(), &res)
		assert.Equal(t, "from CreateSession", res.Token)
	}

	// Valid, already authorized
	{
		u := &user.User{Username: authorizedUsername, Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))
		token, _ := existingToken.SignedString(testSecretKey)
		request.Header.Add("Authorization", token)

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		var res struct {
			Token string `json:"token"`
		}
		json.Unmarshal(response.Body.Bytes(), &res)
		expected, _ := existingToken.SignedString(testSecretKey)
		assert.Equal(t, expected, res.Token)
	}

	// Empty request
	{
		jsonReq, _ := json.Marshal("")
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "json.Unmarshal error\n", response.Body.String())
	}

	// Authorize returns ErrUserNotFound
	{
		u := &user.User{Username: "Authorize returns ErrUserNotFound", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusUnauthorized, response.Code)
		assert.Equal(t,
			`{"message":"`+user.ErrUserNotFound.Error()+`"}`+"\n", response.Body.String())
	}

	// Authorize returns ErrWrongPassword
	{
		u := &user.User{Username: "Authorize returns ErrWrongPassword", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusUnauthorized, response.Code)
		assert.Equal(t,
			`{"message":"`+user.ErrWrongPassword.Error()+`"}`+"\n", response.Body.String())
	}

	// Authorize returns error
	{
		u := &user.User{Username: "Authorize returns error", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.Authorize error\n", response.Body.String())
	}

	// CreateSession returns error
	{
		u := &user.User{Username: "CreateSession returns error", Password: password}
		jsonReq, _ := json.Marshal(u)
		request, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleLogin(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "session.CreateSession error\n", response.Body.String())
	}
}
