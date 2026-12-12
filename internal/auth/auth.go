package auth

import (
	"errors"
	"fmt"
	"net/mail"
	"os"
	"secure-service/internal/models"
	"secure-service/internal/othermethods"
	"secure-service/statustemplate"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret []byte

func InitAuth() {

	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	if len(jwtSecret) < 32 {
		panic("JWT_SECRET must be at least 32 characters long")
	}

}

func HashPassword(password string) (string, error) {

	resultBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(resultBytes), err

}

func CheckPassword(password, hash string) bool {

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	if err != nil {
		return false
	}

	return true
}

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

func ValidateToken(tokenStr string) (*models.Claims, error) {

	var claims models.Claims

	token, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (any, error) {

		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}

		return []byte(othermethods.GetEnv("JWT_SECRET", "")), nil

	})

	if err != nil || !token.Valid {
		return nil, errors.New(statustemplate.Unauthorized401().Message)
	}

	return &claims, nil

}

func ValidatePassword(password string, lengthPassword int) error {

	if len(password) < lengthPassword {
		return fmt.Errorf("password must be at least 8 characters long")
	}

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

func ValidateUsername(username string) bool {

	lengthUsername := len(username)

	if lengthUsername < 2 || lengthUsername > 30 {
		return false
	}

	for _, runeChar := range username {

		char := byte(runeChar)

		switch char {
		case 0b00100000:
			return false
		case 0b00001010:
			return false
		case 0b00001101:
			return false
		case 0b00100111:
			return false
		case 0b00100010:
			return false
		case 0b00111011:
			return false
		case 0b00101101:
			return false
		}

	}

	return true

}
