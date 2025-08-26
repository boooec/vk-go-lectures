package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"redditclone/pkg/session"
	"redditclone/pkg/user"

	"github.com/pkg/errors"
	"go.uber.org/zap"
)

type UserHandler struct {
	Logger      *zap.SugaredLogger
	UserRepo    user.UserRepo
	SessManager session.SessionsManager
}

func (handler *UserHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "io.ReadAll error", http.StatusInternalServerError)
		return
	}
	r.Body.Close()

	u := &user.User{}
	if err = json.Unmarshal(body, u); err != nil || u == nil {
		handler.Logger.Errorln(err, u)
		http.Error(w, "json.Unmarshal error", http.StatusInternalServerError)
		return
	}

	err = handler.UserRepo.CreateUser(u)
	if err != nil {
		if !errors.Is(err, user.ErrAlreadyRegistered) {
			handler.Logger.Errorln(err, u)
			http.Error(w, "repo.CreateUser error", http.StatusInternalServerError)
			return
		}

		// errors.Is(err, user.ErrAlreadyRegistered) == true
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		err = json.NewEncoder(w).Encode(ErrorsResponse{
			Errors: []ErrorResponse{
				{
					Location: "body",
					Param:    "username",
					Value:    u.Username,
					Msg:      user.ErrAlreadyRegistered.Error(),
				},
			},
		})
		if err != nil {
			handler.Logger.Errorln(err)
			http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
		}
		return
	}

	// Authorize created user
	token, errCreateSession := handler.SessManager.CreateSession(u)
	if errCreateSession != nil || u == nil {
		handler.Logger.Errorln(errCreateSession, u)
		http.Error(w, "session.CreateSession error", http.StatusInternalServerError)
		return
	}

	handler.Logger.Infof("created and authorized user %v (%v)", u.ID, u.Username)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *UserHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "io.ReadAll error", http.StatusInternalServerError)
		return
	}
	r.Body.Close()

	u := &user.User{}
	if err = json.Unmarshal(body, u); err != nil || u == nil {
		handler.Logger.Errorln(err, u)
		http.Error(w, "json.Unmarshal error", http.StatusInternalServerError)
		return
	}

	// Check that user exists and password valid
	if err = handler.UserRepo.Authorize(u); err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			err = user.ErrUserNotFound
		} else if errors.Is(err, user.ErrWrongPassword) {
			err = user.ErrWrongPassword
		}
		if err == user.ErrUserNotFound || err == user.ErrWrongPassword {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			err = json.NewEncoder(w).Encode(map[string]string{
				"message": err.Error(),
			})
			if err != nil {
				handler.Logger.Errorln(err)
				http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
			}
			return
		}
		handler.Logger.Errorln(err)
		http.Error(w, "repo.Authorize error", http.StatusInternalServerError)
		return
	}

	// Check that user not already authorized
	tokenString := r.Header.Get("Authorization")
	userJwt, errJwt := handler.SessManager.GetUserBySessionToken(tokenString)
	if errJwt == nil && userJwt.Username == u.Username {
		handler.Logger.Infof("user %v (%v) already authorized", u.ID, u.Username)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(map[string]string{
			"token": tokenString,
		})
		if err != nil {
			handler.Logger.Errorln(err)
			http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
		}
		return
	}

	token, errCreateSession := handler.SessManager.CreateSession(u)
	if errCreateSession != nil {
		handler.Logger.Errorln(errCreateSession, u)
		http.Error(w, "session.CreateSession error", http.StatusInternalServerError)
		return
	}

	handler.Logger.Infof("user %v (%v) was successfully authorized", u.ID, u.Username)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}
