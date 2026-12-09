package middleware

import (
	"context"
	"net/http"
	"secure-service/internal/auth"
	"secure-service/internal/handlers/responser"
	"secure-service/statustemplate"
	"strings"
)

// AuthMiddleware проверяет JWT токен и устанавливает контекст пользователя
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, "Bearer") {
			responser.SendErrorResponse(w, statustemplate.Unauthorized401())
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := auth.ValidateToken(tokenStr)

		if err != nil && err.Error() == statustemplate.Unauthorized401().Message {
			responser.SendErrorResponse(w, statustemplate.Unauthorized401())
			return
		}

		ctx := context.WithValue(r.Context(), "userID", claims.UserID)

		next.ServeHTTP(w, r.WithContext(ctx))

	}

}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(r *http.Request) (int, bool) {

	id, ok := r.Context().Value("userID").(int)

	return id, ok
}
