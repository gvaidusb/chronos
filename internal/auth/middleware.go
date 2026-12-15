package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type contextKey string

const userIdContextKey contextKey = "userId"

func AuthMiddleware(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			token := parts[1]

			userId, err := ValidateAccessToken(token, secret)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIdContextKey, userId)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}

func UserIdFromContext(ctx context.Context) (uuid.UUID, bool) {
	userId, ok := ctx.Value(userIdContextKey).(uuid.UUID)

	if !ok {
		return uuid.Nil, false
	}

	return userId, true
}
