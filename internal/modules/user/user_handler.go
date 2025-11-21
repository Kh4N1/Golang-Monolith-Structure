package user

import (
	"my-monolith/internal/platform/auth"
	"my-monolith/pkg/httperr"
	"my-monolith/pkg/jsonutil"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	service *UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// ============================================================================
// Profile Management
// ============================================================================

// GetProfile retrieves the current user's profile
// GET /api/v1/users/me
// Auth: Required

// GetProfile retrieves the current user's profile
// @Summary      Get Current User Profile
// @Description  Get the profile of the currently authenticated user with roles
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.SuccessResponse{data=UserProfileResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/users/me [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	user := auth.MustGetUser(c)

	// Load user with roles
	profile, err := h.service.GetProfile(user.ID)
	if err != nil {
		httperr.InternalServerError(c, "Failed to load user profile")
		return
	}

	jsonutil.Success(c, profile)
}

// UpdateProfile updates the current user's profile
// PUT /api/v1/users/me
// Auth: Required

// UpdateProfile updates the current user's profile
// @Summary      Update User Profile
// @Description  Update the currently authenticated user's profile information
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body  UpdateProfileRequest  true  "Profile update data"
// @Success      200  {object}  jsonutil.SuccessResponse{data=UserProfileResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/users/me [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	user := auth.MustGetUser(c)

	var req UpdateProfileRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	// Update profile
	updatedProfile, err := h.service.UpdateProfile(user.ID, &req)
	if err != nil {
		httperr.InternalServerError(c, "Failed to update profile")
		return
	}

	jsonutil.Updated(c, updatedProfile)
}

// UploadAvatar handles user avatar upload
// POST /api/v1/users/me/avatar
// Auth: Required

// UploadAvatar handles user avatar upload
// @Summary      Upload User Avatar
// @Description  Upload a new avatar image for the currently authenticated user
// @Tags         users
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        avatar  formData  file  true  "Avatar image file (max 5MB, JPEG/PNG/GIF/WebP)"
// @Success      200  {object}  jsonutil.SuccessResponse{data=AvatarUploadResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/users/me/avatar [post]
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	user := auth.MustGetUser(c)

	// Get file from form
	file, err := c.FormFile("avatar")
	if err != nil {
		httperr.BadRequest(c, "Avatar file is required")
		return
	}

	// Validate file
	if err := validateAvatarFile(file); err != nil {
		httperr.BadRequest(c, err.Error())
		return
	}

	// Upload to SeaweedFS
	avatarURL, err := h.service.UploadAvatar(user.ID, file)
	if err != nil {
		httperr.InternalServerError(c, "Failed to upload avatar")
		return
	}

	jsonutil.Success(c, gin.H{
		"message":    "Avatar uploaded successfully",
		"avatar_url": avatarURL,
	})
}