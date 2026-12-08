package middleware

import (
	"context"
	"fmt"
	"net/http"
	"secure-service/internal/handlers/responser"
	"secure-service/internal/models"
	"secure-service/internal/othermethods"
	"secure-service/statustemplate"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	// TODO: Добавьте необходимые импорты:
	// "context"
	// "strings"
)

// AuthMiddleware проверяет JWT токен и устанавливает контекст пользователя
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, "Bearer") {
			responser.SendErrorResponse(w, statustemplate.CreatedNewStatus(http.StatusUnauthorized, "Unauthorized"))
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {

			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}

			return []byte(othermethods.GetEnv("JWT_SECRET", "")), nil

		})

		if err != nil || !token.Valid {
			responser.SendErrorResponse(w, statustemplate.CreatedNewStatus(http.StatusUnauthorized, "Unauthorized"))
			return
		}

		fmt.Println(token.Claims.(models.Claims).ID)

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), "userID", token.Claims.(models.Claims).ID)))

		// TODO: Реализуйте проверку JWT токена
		//
		// Что нужно сделать:
		// 1. Импортируйте "context" и "strings"
		// 2. Получите заголовок Authorization из запроса
		// 3. Проверьте, что заголовок не пустой
		// 4. Проверьте формат "Bearer <token>" и извлеките токен
		// 5. Валидируйте токен с помощью ValidateToken() из auth.go
		// 6. Добавьте данные пользователя в контекст запроса
		// 7. Передайте управление следующему обработчику
		//
		// Если токен невалиден - верните 401 Unauthorized
		// Если токен отсутствует - верните 401 Unauthorized
		//
		// Используйте:
		// - r.Header.Get("Authorization")
		// - strings.TrimPrefix(authHeader, "Bearer ")
		// - context.WithValue(r.Context(), "userID", claims.UserID)
		// - next.ServeHTTP(w, r.WithContext(ctx))

	}

}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(r *http.Request) (int, bool) {
	// TODO: Реализуйте извлечение userID из контекста
	//
	// Что нужно сделать:
	// 1. Используйте r.Context().Value("userID")
	// 2. Проведите type assertion к int
	// 3. Верните значение и булевый флаг успешности
	//
	// Пример: userID, ok := r.Context().Value("userID").(int)

	return 0, false
}
