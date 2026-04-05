package auth

// LoginParams contains fields for login authentication
type LoginParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ResetPasswordParams contains fields for password reset
type ResetPasswordParams struct {
	Email string `json:"email"`
}

// AuthResult represents the authentication result
type AuthResult struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Token string `json:"token"`
}

// AuthStatus represents the result of an auth operation
type AuthStatus struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
