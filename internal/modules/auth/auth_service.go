package auth

import (
	"context"
	"fmt"
	"my-monolith/internal/platform/config"

	"github.com/Nerzal/gocloak/v13"
)

type AuthService struct {
	keycloak *gocloak.GoCloak
	config   *config.Config
}

func NewAuthService(kc *gocloak.GoCloak, cfg *config.Config) *AuthService {
	return &AuthService{
		keycloak: kc,
		config:   cfg,
	}
}

// Login proxies the user credentials to Keycloak to obtain a JWT access token
func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Perform the login directly against Keycloak
	token, err := s.keycloak.Login(
		ctx,
		s.config.Keycloak.ClientID,
		s.config.Keycloak.ClientSecret,
		s.config.Keycloak.Realm,
		req.Username,
		req.Password,
	)

	if err != nil {
		return nil, fmt.Errorf("keycloak login failed: %w", err)
	}

	return &LoginResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		TokenType:    token.TokenType,
	}, nil
}

// Register creates a new user in Keycloak and assigns the default 'user' role
func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) error {
	// 1. Get an Admin Token (required to create users and assign roles)
	// We typically use the 'master' realm for admin operations
	adminToken, err := s.keycloak.LoginAdmin(
		ctx,
		s.config.Keycloak.AdminUser,
		s.config.Keycloak.AdminPass,
		"master", 
	)
	if err != nil {
		return fmt.Errorf("failed to authenticate as admin: %w", err)
	}

	// 2. Define the Keycloak User Representation
	user := gocloak.User{
		Username:      gocloak.StringP(req.Username),
		Email:         gocloak.StringP(req.Email),
		FirstName:     gocloak.StringP(req.FirstName),
		LastName:      gocloak.StringP(req.LastName),
		Enabled:       gocloak.BoolP(true), // Enable immediately
		EmailVerified: gocloak.BoolP(true), // Skip email verification for now (auto-verify)
		Credentials: &[]gocloak.CredentialRepresentation{
			{
				Type:      gocloak.StringP("password"),
				Value:     gocloak.StringP(req.Password),
				Temporary: gocloak.BoolP(false), // Permanent password
			},
		},
	}

	// 3. Create the User in Keycloak
	userID, err := s.keycloak.CreateUser(
		ctx, 
		adminToken.AccessToken, 
		s.config.Keycloak.Realm, 
		user,
	)
	if err != nil {
		return fmt.Errorf("failed to create user in keycloak: %w", err)
	}

	// 4. Assign the Default "user" Role
	// First, fetch the role definition to get its internal ID (UUID)
	role, err := s.keycloak.GetRealmRole(
		ctx, 
		adminToken.AccessToken, 
		s.config.Keycloak.Realm, 
		"user",
	)
	if err != nil {
		// If role doesn't exist, we log/return but don't fail the registration completely
		return nil 
	}

	// Perform the assignment
	err = s.keycloak.AddRealmRoleToUser(
		ctx, 
		adminToken.AccessToken, 
		s.config.Keycloak.Realm, 
		userID, 
		[]gocloak.Role{*role},
	)
	if err != nil {
		return fmt.Errorf("user created but failed to assign default role: %w", err)
	}

	return nil
}

// RefreshToken exchanges a refresh token for a new access token pair
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	token, err := s.keycloak.RefreshToken(
		ctx,
		refreshToken,
		s.config.Keycloak.ClientID,
		s.config.Keycloak.ClientSecret,
		s.config.Keycloak.Realm,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	return &LoginResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		TokenType:    token.TokenType,
	}, nil
}

// GetUserInfo fetches the user details from Keycloak using the access token
func (s *AuthService) GetUserInfo(ctx context.Context, accessToken string) (*UserInfoResponse, error) {
	// Call Keycloak UserInfo endpoint
	info, err := s.keycloak.GetUserInfo(
		ctx,
		accessToken,
		s.config.Keycloak.Realm,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Map gocloak response to our DTO
	return &UserInfoResponse{
		Sub:               *info.Sub,
		Name:              *info.Name,
		GivenName:         *info.GivenName,
		FamilyName:        *info.FamilyName,
		PreferredUsername: *info.PreferredUsername,
		Email:             *info.Email,
		EmailVerified:     *info.EmailVerified,
	}, nil
}