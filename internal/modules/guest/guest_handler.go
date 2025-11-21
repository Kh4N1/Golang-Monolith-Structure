package guest

import (
	"my-monolith/internal/platform/auth"
	"my-monolith/pkg/httperr"
	"my-monolith/pkg/jsonutil"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GuestHandler handles guest-related HTTP requests
type GuestHandler struct {
	db           *gorm.DB
	guestManager *auth.GuestManager
}

// NewGuestHandler creates a new guest handler
func NewGuestHandler(db *gorm.DB, guestManager *auth.GuestManager) *GuestHandler {
	return &GuestHandler{
		db:           db,
		guestManager: guestManager,
	}
}

// ============================================================================
// Guest Token Management
// ============================================================================

// CreateToken generates a new guest token
// POST /api/v1/guest/token

// CreateToken generates a new guest token
// @Summary      Create Guest Token
// @Description  Generate a temporary guest session token for unauthenticated access
// @Tags         guest
// @Accept       json
// @Produce      json
// @Success      200  {object}  jsonutil.SuccessResponse{data=GuestTokenResponse}
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/guest/token [post]
func (h *GuestHandler) CreateToken(c *gin.Context) {
	token, session, err := h.guestManager.GenerateGuestToken(c)
	if err != nil {
		httperr.InternalServerError(c, "Failed to create guest token")
		return
	}

	jsonutil.Created(c, gin.H{
		"token":      token,
		"session_id": session.SessionID,
		"expires_at": session.ExpiresAt,
		"message":    "Guest token created. Use this in Authorization header as 'Bearer <token>'",
	})
}

// GetSession retrieves current session information
// GET /api/v1/guest/session
// Requires: Guest token or authenticated user

// GetSession retrieves current session information
// @Summary      Get Guest Session
// @Description  Get information about the current guest or authenticated user session
// @Tags         guest
// @Accept       json
// @Produce      json
// @Security     GuestAuth
// @Success      200  {object}  jsonutil.SuccessResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Router       /api/v1/guest/session [get]
func (h *GuestHandler) GetSession(c *gin.Context) {
	// Check if authenticated user
	if !auth.IsGuest(c) {
		user := auth.GetUser(c)
		jsonutil.Success(c, gin.H{
			"type":    "authenticated",
			"message": "You are authenticated, not a guest",
			"user": gin.H{
				"id":         user.ID,
				"email":      user.Email,
				"first_name": user.FirstName,
				"last_name":  user.LastName,
			},
		})
		return
	}

	// Return guest session info
	session := auth.GetGuestSession(c)
	if session == nil {
		httperr.NotFound(c, "Guest session not found")
		return
	}

	jsonutil.Success(c, gin.H{
		"type":    "guest",
		"session": session,
	})
}

// ConvertToUser converts a guest session to a registered user
// POST /api/v1/guest/convert
// Requires: Authenticated user (must login first)

// ConvertToUser converts a guest session to a registered user
// @Summary      Convert Guest to User
// @Description  Link a guest session to a newly registered user account
// @Tags         guest
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body  ConvertGuestRequest  true  "Conversion data"
// @Success      200  {object}  jsonutil.SuccessResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Router       /api/v1/guest/convert [post]
func (h *GuestHandler) ConvertToUser(c *gin.Context) {
	user := auth.GetUser(c)
	if user == nil {
		httperr.Unauthorized(c, "Authentication required")
		return
	}

	// Get session ID from request or context
	var req ConvertGuestRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.BadRequest(c, "Invalid request body")
		return
	}

	// Convert guest session to user
	if err := h.guestManager.ConvertGuestToUser(req.SessionID, user.ID); err != nil {
		httperr.InternalServerError(c, "Failed to convert guest session")
		return
	}

	jsonutil.Success(c, gin.H{
		"message":    "Guest session successfully converted to user account",
		"user_id":    user.ID,
		"session_id": req.SessionID,
	})
}

// ============================================================================
// Public Content Handlers (with guest tracking)
// ============================================================================

// GetPublicContent serves public content with optional tracking
// GET /api/v1/public/content
// Auth: Optional (guest or authenticated)

// GetPublicContent serves public content with optional tracking
// @Summary      Get Public Content
// @Description  Access public content (works for anyone - guest, authenticated, or anonymous)
// @Tags         public
// @Accept       json
// @Produce      json
// @Success      200  {object}  jsonutil.SuccessResponse
// @Router       /api/v1/public/content [get]
func (h *GuestHandler) GetPublicContent(c *gin.Context) {
	userType := "anonymous"
	var identifier string

	if auth.IsAuthenticated(c) {
		userType = "authenticated"
		if user := auth.GetUser(c); user != nil {
			identifier = user.Email
		}
	} else if auth.IsGuest(c) {
		userType = "guest"
		if session := auth.GetGuestSession(c); session != nil {
			identifier = session.SessionID
		}
	}

	jsonutil.Success(c, gin.H{
		"message":    "Public content - accessible by anyone",
		"user_type":  userType,
		"identifier": identifier,
	})
}

// GetTrackedContent serves tracked content with detailed user info
// GET /api/v1/public/tracked
// Auth: Optional (guest or authenticated)

// GetTrackedContent serves tracked content with detailed user info
// @Summary      Get Tracked Content
// @Description  Access public content with user tracking (guest or authenticated)
// @Tags         public
// @Accept       json
// @Produce      json
// @Success      200  {object}  jsonutil.SuccessResponse
// @Router       /api/v1/public/tracked [get]
func (h *GuestHandler) GetTrackedContent(c *gin.Context) {
	var identifier string
	var metadata map[string]interface{}

	if auth.IsGuest(c) {
		if session := auth.GetGuestSession(c); session != nil {
			identifier = session.SessionID
			metadata = map[string]interface{}{
				"ip_address":    session.IPAddress,
				"user_agent":    session.UserAgent,
				"page_views":    session.PageViews,
				"last_activity": session.LastActivity,
			}
		}
	} else if user := auth.GetUser(c); user != nil {
		identifier = user.Email
		metadata = map[string]interface{}{
			"user_id":    user.ID,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
		}
	}

	jsonutil.Success(c, gin.H{
		"message":    "Tracked content",
		"is_guest":   auth.IsGuest(c),
		"identifier": identifier,
		"metadata":   metadata,
	})
}