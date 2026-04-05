package user

// CreateUserParams represents input data required to create a new user.
type CreateUserParams struct {
	Name     string
	Email    string
	Password string
}

// RegisterParams represents internal registration data.
type RegisterParams struct {
	Name     string
	Email    string
	Password string
}

// UpdateUserParams represents fields that can be updated.
type UpdateUserParams struct {
	Name  *string
	Email *string
}

// UserResult represents public user data returned by APIs.
type UserResult struct {
	ID    string
	Name  string
	Email string
}

// AuthResult represents authentication response after login.
type AuthResult struct {
	ID    string
	Name  string
	Email string
	Token string
}
