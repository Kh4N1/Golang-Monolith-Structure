package auth

import (
	"strings"
	"my-monolith/pkg/httperr"
	"my-monolith/pkg/jsonutil"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *AuthService
}

func NewAuthHandler(service *AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// Login handles user authentication
// @Summary      User Login
// @Description  Authenticate with username and password to get a JWT access token from Keycloak
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "Login Credentials"
// @Success      200      {object}  jsonutil.SuccessResponse{data=LoginResponse}
// @Failure      400      {object}  httperr.ErrorResponse
// @Failure      401      {object}  httperr.ErrorResponse
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	resp, err := h.service.Login(c.Request.Context(), &req)
	if err != nil {
		// We treat any login error as Unauthorized to avoid leaking existence of users
		httperr.Unauthorized(c, "Invalid username or password")
		return
	}

	jsonutil.Success(c, resp)
}

// Register handles new user registration
// @Summary      Register User
// @Description  Create a new user account in Keycloak and assign the default 'user' role
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      RegisterRequest  true  "User Registration Data"
// @Success      201      {object}  jsonutil.MessageResponse
// @Failure      400      {object}  httperr.ErrorResponse
// @Failure      409      {object}  httperr.ErrorResponse
// @Failure      500      {object}  httperr.ErrorResponse
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	if err := h.service.Register(c.Request.Context(), &req); err != nil {
		httperr.InternalServerError(c, "Registration failed: "+err.Error())
		return
	}

	jsonutil.Created(c, gin.H{"message": "User registered successfully"})
}

// RefreshToken handles token refresh
// @Summary      Refresh Token
// @Description  Get a new Access Token using a valid Refresh Token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      RefreshTokenRequest  true  "Refresh Token"
// @Success      200      {object}  jsonutil.SuccessResponse{data=LoginResponse}
// @Failure      400      {object}  httperr.ErrorResponse
// @Failure      401      {object}  httperr.ErrorResponse
// @Router       /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	resp, err := h.service.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		httperr.Unauthorized(c, "Invalid or expired refresh token")
		return
	}

	jsonutil.Success(c, resp)
}

// GetUserInfo handles getting user information
// @Summary      Get User Info
// @Description  Get information about the currently authenticated user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200      {object}  jsonutil.SuccessResponse{data=UserInfoResponse}
// @Failure      401      {object}  httperr.ErrorResponse
// @Failure      500      {object}  httperr.ErrorResponse
// @Router       /api/v1/auth/me [get]
func (h *AuthHandler) GetUserInfo(c *gin.Context) {
	// Extract the token directly from the header to pass to Keycloak
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		httperr.Unauthorized(c, "Authorization header required")
		return
	}

	// Strip "Bearer " prefix
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	resp, err := h.service.GetUserInfo(c.Request.Context(), token)
	if err != nil {
		httperr.Unauthorized(c, "Failed to fetch user info: "+err.Error())
		return
	}

	jsonutil.Success(c, resp)
}