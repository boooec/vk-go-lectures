package middleware

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

func AccessLogger(logger *zap.SugaredLogger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Infof(`new request: "%v, served in %v"`, r.Method+":"+r.URL.Path, time.Since(start))
	})
}
