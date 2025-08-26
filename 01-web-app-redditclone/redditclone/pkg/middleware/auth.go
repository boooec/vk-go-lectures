package middleware

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"redditclone/pkg/session"
	"redditclone/pkg/user"

	"go.uber.org/zap"
)

var (
	/*
		User must be authorized:
			POST:/api/posts
			POST:/api/post/{postID}
			GET:/api/post/{postID}/(un|up|down)vote
			DELETE:/api/post/{postID}
			DELETE:/api/post/{postID}/{commID}

		Can stay unauthorized:
			GET:/
			POST:/api/register
			POST:/api/login
			GET:/api/posts/
			GET:/api/posts/{category}
			GET:/api/user/{username}
			GET:/api/post/{postID}
	*/
	routesRequiringAuthorization = []*regexp.Regexp{
		regexp.MustCompile(`^POST:/api/posts$`),
		regexp.MustCompile(`^POST:/api/post/.+$`),
		regexp.MustCompile(`^GET:/api/post/.+/(un|up|down)vote$`),
		regexp.MustCompile(`^DELETE:/api/post/.+/.+$`),
		regexp.MustCompile(`^DELETE:/api/post/.+$`),
	}
)

func requiresAuthorization(fullPath string) bool {
	for _, route := range routesRequiringAuthorization {
		if route.MatchString(fullPath) {
			return true
		}
	}
	return false
}

func Auth(logger *zap.SugaredLogger, sm session.SessionsManager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fullPath := r.Method + ":" + r.URL.Path
		if !requiresAuthorization(fullPath) {
			logger.Infof(`"%v": can continue without authorization`, fullPath)
			next.ServeHTTP(w, r)
			return
		}

		u, err := getUserFromRequest(logger, sm, r)
		if err != nil {
			if errors.Is(err, session.ErrNoAuth) {
				http.Error(w, err.Error(), http.StatusUnauthorized)
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			logger.Infof(`"%v": user authorization failed`, fullPath)
			return
		}
		if u == nil {
			logger.Errorf(`"%v", user is nil`, fullPath)
			http.Error(w, "user is nil", http.StatusInternalServerError)
			return
		}

		logger.Infof(`"%v": user %v (%v) authorized`, fullPath, u.ID, u.Username)
		next.ServeHTTP(w, r.WithContext(session.ContextWithUser(r.Context(), u)))
	})
}

// getUserFromRequest also logs internal errors and returns user-safe error.Error()
func getUserFromRequest(logger *zap.SugaredLogger, sm session.SessionsManager, r *http.Request) (*user.User, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		logger.Infof("authorization header missing")
		return nil, errors.New("authorization header missing")
	}

	authHeaderParts := strings.Split(authHeader, " ")
	if len(authHeaderParts) != 2 || authHeaderParts[0] != "Bearer" {
		logger.Infof("invalid Authorization header format:", authHeader)
		return nil, errors.New("invalid Authorization header format")
	}

	u, err := sm.GetUserBySessionToken(authHeaderParts[1])
	if err != nil {
		logger.Errorln(err)
		return nil, session.ErrNoAuth
	}

	return u, nil
}
