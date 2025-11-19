package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/avukadin/goapi/api"
	"github.com/avukadin/goapi/internal/tools"
	logrus "github.com/sirupsen/logrus"
)

var UnAuthorizedError = errors.New("Invalid username or token")

// key for database interface's context
type contextKey string

const dbKey contextKey = "database"

// Injects DB interface into the request context
func DBMiddleware(db tools.DataBaseInterface) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Add database to context
			ctx := context.WithValue(r.Context(), dbKey, db)

			// Call the next handler with new context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Logic for Authorizing http request

		var username string = r.URL.Query().Get("username")
		var token = r.Header.Get("Authorization")

		if username == "" || token == "" {
			logrus.Error(UnAuthorizedError)
			api.RequestErrorHandler(w, UnAuthorizedError)

			return
		}

		db, ok := r.Context().Value(dbKey).(tools.DataBaseInterface)

		if !ok {
			logrus.Error("Could not retrieve database from context")
			api.InternalErrorHandler(w)
			return
		}

		var loginDetails *tools.LoginDetails
		loginDetails = db.GetUserLoginDetails(username)

		if loginDetails == nil || (token != (*loginDetails).AuthToken) {
			logrus.Error(UnAuthorizedError)
			api.RequestErrorHandler(w, UnAuthorizedError)
			return
		}

		next.ServeHTTP(w, r)
	})
}
