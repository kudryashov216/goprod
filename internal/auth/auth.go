package auth

import (
	"fmt"
	"net/mail"
	"os"
	"secure-service/internal/models"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	// TODO: Добавьте необходимые импорты:
	// "time"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret []byte

func InitAuth() {

	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	if len(jwtSecret) < 32 {
		panic("JWT_SECRET must be at least 32 characters long")
	}

}

// HashPassword хеширует пароль с использованием bcrypt
func HashPassword(password string) (string, error) {

	resultBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(resultBytes), err

}

// CheckPassword проверяет пароль против хеша
func CheckPassword(password, hash string) bool {
	// TODO: Реализуйте проверку пароля
	//
	// Что нужно сделать:
	// 1. Используйте bcrypt.CompareHashAndPassword()
	// 2. Передайте []byte(hash) и []byte(password)
	// 3. Верните true если ошибки нет, false если есть
	//
	// Документация: https://pkg.go.dev/golang.org/x/crypto/bcrypt#CompareHashAndPassword

	return false // Временная заглушка
}

// GenerateToken создает JWT токен для пользователя
func GenerateToken(user *models.User) (string, error) {

	claims := models.Claims{
		UserID:   user.ID,
		Email:    user.Email,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return newToken.SignedString(jwtSecret)

}

// ValidateToken проверяет и парсит JWT токен
func ValidateToken(tokenString string) (*models.Claims, error) {
	// TODO: Реализуйте валидацию JWT токена
	//
	// Что нужно сделать:
	// 1. Создайте пустую структуру claims := &Claims{}
	// 2. Используйте jwt.ParseWithClaims() для парсинга токена
	// 3. В keyFunc проверьте, что алгоритм подписи HMAC (*jwt.SigningMethodHMAC)
	// 4. Верните jwtSecret как ключ для проверки подписи
	// 5. Проверьте, что токен валиден (token.Valid)
	// 6. Верните claims и ошибку
	//
	// Подсказка: keyFunc - это функция func(token *jwt.Token) (interface{}, error)

	return nil, fmt.Errorf("not implemented - реализуйте валидацию JWT токена")
}

// ValidatePassword проверяет требования к паролю
func ValidatePassword(password string, lengthPassword int) error {

	if len(password) < lengthPassword {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	// TODO: Добавьте дополнительные проверки если необходимо
	// Идеи для улучшения:
	// - проверка наличия цифр
	// - проверка наличия заглавных букв
	// - проверка наличие специальных символов

	return nil
}

func ValidateEmail(email string) bool {

	if email == "" {
		return false
	}

	p, err := mail.ParseAddress(email)

	if err != nil {
		return false
	}

	addr := p.Address

	if strings.IndexByte(addr, ' ') >= 0 {
		return false
	}

	host := strings.SplitN(addr, "@", 2)[1]

	if !strings.Contains(host, ".") {
		return false
	}

	return true

}
