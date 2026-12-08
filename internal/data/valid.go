package data

import (
	"fmt"
	"secure-service/internal/auth"
	"secure-service/internal/models"
	"strings"
)

func ValidateRegisterRequest(inputData *models.RegisterRequest) bool {

	if !auth.ValidateEmail(inputData.Email) {
		return false
	}

	if err := auth.ValidatePassword(inputData.Password, 8); err != nil {
		return false
	}

	if strings.TrimSpace(inputData.Username) == "" {
		return false
	}

	return true

}

func ValidateLoginRequest(req *models.LoginRequest) error {

	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}

	return nil

}
