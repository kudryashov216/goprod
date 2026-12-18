package middleware

import (
	"context"
	"net/http"
	"secure-service/internal/auth"
	"secure-service/internal/handlers/responser"
	"secure-service/statustemplate"
	"strings"
)

type ctxKey int

const (
	userIDKey ctxKey = iota
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, "Bearer ") {
			responser.SendErrorResponse(w, statustemplate.Unauthorized401())
			return
		}

		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		if tokenStr == "" {
			responser.SendErrorResponse(w, statustemplate.Unauthorized401())
			return
		}

		claims, err := auth.ValidateToken(tokenStr)

		if err != nil {
			responser.SendErrorResponse(w, statustemplate.Unauthorized401())
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))

	}

}

func GetUserIDFromContext(r *http.Request) (int, bool) {

	id, ok := r.Context().Value(userIDKey).(int)

	return id, ok

}
