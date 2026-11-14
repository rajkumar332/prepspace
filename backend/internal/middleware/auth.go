package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	db "prepspace/backend/internal/db/generated"
)

type contextKey string

const UserContextKey contextKey = "user"

type AuthedUser struct {
	ID          uuid.UUID
	Email       string
	DisplayName string
}

func RequireAuth(queries *db.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_id")
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			sessionID, err := uuid.Parse(cookie.Value)
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			session, err := queries.GetSessionByID(r.Context(), sessionID)
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			user, err := queries.GetUserByID(r.Context(), session.UserID)
			if err != nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			authedUser := AuthedUser{
				ID:          user.ID,
				Email:       user.Email,
				DisplayName: user.DisplayName,
			}
			ctx := context.WithValue(r.Context(), UserContextKey, authedUser)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUser(ctx context.Context) (AuthedUser, bool) {
	user, ok := ctx.Value(UserContextKey).(AuthedUser)
	return user, ok
}
