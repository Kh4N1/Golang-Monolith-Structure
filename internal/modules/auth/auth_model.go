package auth

// LoginRequest represents the credentials needed to log in
type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"john"`
	Password string `json:"password" binding:"required" example:"User123!"`
}

// LoginResponse mirrors the standard OIDC token response from Keycloak
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// RegisterRequest represents the data needed to create a new user
type RegisterRequest struct {
	Username  string `json:"username" binding:"required,min=3" example:"newuser"`
	Email     string `json:"email" binding:"required,email" example:"newuser@example.com"`
	Password  string `json:"password" binding:"required,min=6" example:"StrongPass123!"`
	FirstName string `json:"first_name" example:"New"`
	LastName  string `json:"last_name" example:"User"`
}

// RefreshTokenRequest represents the request to refresh an access token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// UserInfoResponse represents the user information returned from Keycloak
type UserInfoResponse struct {
	Sub               string `json:"sub"`
	Name              string `json:"name"`
	GivenName         string `json:"given_name"`
	FamilyName        string `json:"family_name"`
	PreferredUsername string `json:"preferred_username"`
	Email             string `json:"email"`
	EmailVerified     bool   `json:"email_verified"`
}