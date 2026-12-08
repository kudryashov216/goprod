package models

func NewAuthResponse(token *string, user *User) *AuthResponse {

	response := AuthResponse{
		JWTToken: *token,
		User:     *user,
	}

	return &response

}
