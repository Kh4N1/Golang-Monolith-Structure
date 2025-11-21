package httperr

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ErrorResponse represents a standardized error response structure
type ErrorResponse struct {
	Error      string                 `json:"error"`                 // HTTP status text (e.g., "Bad Request")
	Message    string                 `json:"message"`               // Human-readable error message
	Code       string                 `json:"code,omitempty"`        // Application-specific error code
	Details    map[string]interface{} `json:"details,omitempty"`     // Additional error details
	RequestID  string                 `json:"request_id,omitempty"`  // Request ID for tracing
	Validation []ValidationError      `json:"validation,omitempty"`  // Validation errors
}

// ValidationError represents a single field validation error
type ValidationError struct {
	Field   string `json:"field"`             // Field name that failed validation
	Message string `json:"message"`           // Human-readable error message
	Tag     string `json:"tag,omitempty"`     // Validation tag that failed (e.g., "required", "email")
	Value   string `json:"value,omitempty"`   // The value that failed (careful with sensitive data)
}

// AppError represents an internal application error with additional context
type AppError struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
	Details    map[string]interface{}
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap implements the errors.Unwrap interface
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError
func NewAppError(statusCode int, code, message string, err error) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
		Err:        err,
		Details:    make(map[string]interface{}),
	}
}

// WithDetail adds a detail to the error
func (e *AppError) WithDetail(key string, value interface{}) *AppError {
	e.Details[key] = value
	return e
}

// respondWithError sends a standardized error response
func respondWithError(c *gin.Context, statusCode int, errorType, message, code string, details map[string]interface{}, validation []ValidationError) {
	response := ErrorResponse{
		Error:      errorType,
		Message:    message,
		Code:       code,
		Details:    details,
		Validation: validation,
	}

	// Add request ID if available (from middleware)
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = fmt.Sprintf("%v", reqID)
	}

	c.JSON(statusCode, response)
}

// ============================================================================
// Standard HTTP Error Responses
// ============================================================================

// BadRequest responds with 400 Bad Request
func BadRequest(c *gin.Context, message string) {
	respondWithError(c, http.StatusBadRequest, "Bad Request", message, "", nil, nil)
	c.Abort()
}

// BadRequestWithCode responds with 400 Bad Request and a custom error code
func BadRequestWithCode(c *gin.Context, message, code string) {
	respondWithError(c, http.StatusBadRequest, "Bad Request", message, code, nil, nil)
	c.Abort()
}

// Unauthorized responds with 401 Unauthorized
func Unauthorized(c *gin.Context, message string) {
	respondWithError(c, http.StatusUnauthorized, "Unauthorized", message, "", nil, nil)
	c.Abort()
}

// UnauthorizedWithCode responds with 401 Unauthorized and a custom error code
func UnauthorizedWithCode(c *gin.Context, message, code string) {
	respondWithError(c, http.StatusUnauthorized, "Unauthorized", message, code, nil, nil)
	c.Abort()
}

// Forbidden responds with 403 Forbidden
func Forbidden(c *gin.Context, message string) {
	respondWithError(c, http.StatusForbidden, "Forbidden", message, "", nil, nil)
	c.Abort()
}

// ForbiddenWithCode responds with 403 Forbidden and a custom error code
func ForbiddenWithCode(c *gin.Context, message, code string) {
	respondWithError(c, http.StatusForbidden, "Forbidden", message, code, nil, nil)
	c.Abort()
}

// NotFound responds with 404 Not Found
func NotFound(c *gin.Context, message string) {
	respondWithError(c, http.StatusNotFound, "Not Found", message, "", nil, nil)
	c.Abort()
}

// NotFoundWithCode responds with 404 Not Found and a custom error code
func NotFoundWithCode(c *gin.Context, message, code string) {
	respondWithError(c, http.StatusNotFound, "Not Found", message, code, nil, nil)
	c.Abort()
}

// Conflict responds with 409 Conflict
func Conflict(c *gin.Context, message string) {
	respondWithError(c, http.StatusConflict, "Conflict", message, "", nil, nil)
	c.Abort()
}

// ConflictWithCode responds with 409 Conflict and a custom error code
func ConflictWithCode(c *gin.Context, message, code string) {
	respondWithError(c, http.StatusConflict, "Conflict", message, code, nil, nil)
	c.Abort()
}

// UnprocessableEntity responds with 422 Unprocessable Entity
func UnprocessableEntity(c *gin.Context, message string) {
	respondWithError(c, http.StatusUnprocessableEntity, "Unprocessable Entity", message, "", nil, nil)
	c.Abort()
}

// TooManyRequests responds with 429 Too Many Requests
func TooManyRequests(c *gin.Context, message string) {
	respondWithError(c, http.StatusTooManyRequests, "Too Many Requests", message, "", nil, nil)
	c.Abort()
}

// InternalServerError responds with 500 Internal Server Error
func InternalServerError(c *gin.Context, message string) {
	respondWithError(c, http.StatusInternalServerError, "Internal Server Error", message, "", nil, nil)
	c.Abort()
}

// InternalServerErrorWithCode responds with 500 and a custom error code
func InternalServerErrorWithCode(c *gin.Context, message, code string) {
	respondWithError(c, http.StatusInternalServerError, "Internal Server Error", message, code, nil, nil)
	c.Abort()
}

// ServiceUnavailable responds with 503 Service Unavailable
func ServiceUnavailable(c *gin.Context, message string) {
	respondWithError(c, http.StatusServiceUnavailable, "Service Unavailable", message, "", nil, nil)
	c.Abort()
}

// ============================================================================
// Validation Error Handling
// ============================================================================

// ValidationErrors responds with 422 and validation errors
func ValidationErrors(c *gin.Context, validationErrors []ValidationError) {
	respondWithError(c, http.StatusUnprocessableEntity, "Validation Failed", "The request data is invalid", "VALIDATION_ERROR", nil, validationErrors)
	c.Abort()
}

// HandleValidationError processes validator.ValidationErrors and responds with 422
func HandleValidationError(c *gin.Context, err error) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		validationErrors := make([]ValidationError, 0, len(ve))
		for _, fe := range ve {
			validationErrors = append(validationErrors, ValidationError{
				Field:   fe.Field(),
				Message: getValidationErrorMessage(fe),
				Tag:     fe.Tag(),
			})
		}
		ValidationErrors(c, validationErrors)
		return
	}
	
	// If it's not a validation error, treat as bad request
	BadRequest(c, err.Error())
}

// getValidationErrorMessage returns a human-readable message for a validation error
func getValidationErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fe.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", fe.Field(), fe.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", fe.Field(), fe.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", fe.Field(), fe.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", fe.Field(), fe.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", fe.Field(), fe.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", fe.Field(), fe.Param())
	case "alpha":
		return fmt.Sprintf("%s must contain only alphabetic characters", fe.Field())
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", fe.Field())
	case "numeric":
		return fmt.Sprintf("%s must be a valid number", fe.Field())
	case "url":
		return fmt.Sprintf("%s must be a valid URL", fe.Field())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", fe.Field())
	case "oneof":
		return fmt.Sprintf("%s must be one of [%s]", fe.Field(), fe.Param())
	default:
		return fmt.Sprintf("%s failed validation (%s)", fe.Field(), fe.Tag())
	}
}

// ============================================================================
// Custom Error Handling
// ============================================================================

// HandleAppError processes an AppError and responds appropriately
func HandleAppError(c *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		respondWithError(c, appErr.StatusCode, http.StatusText(appErr.StatusCode), appErr.Message, appErr.Code, appErr.Details, nil)
		c.Abort()
		return
	}
	
	// Default to internal server error for unknown errors
	InternalServerError(c, "An unexpected error occurred")
}

// HandleError is a generic error handler that attempts to determine the appropriate response
func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	// Check for AppError
	var appErr *AppError
	if errors.As(err, &appErr) {
		HandleAppError(c, err)
		return
	}

	// Check for validation errors
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		HandleValidationError(c, err)
		return
	}

	// Default to internal server error
	InternalServerError(c, "An unexpected error occurred")
}

// ============================================================================
// Common Application Errors (Factory Functions)
// ============================================================================

// ErrUserNotFound creates a user not found error
func ErrUserNotFound() *AppError {
	return NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "User not found", nil)
}

// ErrEmailAlreadyExists creates an email conflict error
func ErrEmailAlreadyExists() *AppError {
	return NewAppError(http.StatusConflict, "EMAIL_EXISTS", "Email address already exists", nil)
}

// ErrInvalidCredentials creates an invalid credentials error
func ErrInvalidCredentials() *AppError {
	return NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password", nil)
}

// ErrInvalidToken creates an invalid token error
func ErrInvalidToken() *AppError {
	return NewAppError(http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired token", nil)
}

// ErrInsufficientPermissions creates a permissions error
func ErrInsufficientPermissions() *AppError {
	return NewAppError(http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "You do not have permission to perform this action", nil)
}

// ErrResourceNotFound creates a generic resource not found error
func ErrResourceNotFound(resourceType string) *AppError {
	return NewAppError(http.StatusNotFound, "RESOURCE_NOT_FOUND", fmt.Sprintf("%s not found", resourceType), nil)
}

// ErrDatabaseError creates a database error
func ErrDatabaseError(err error) *AppError {
	return NewAppError(http.StatusInternalServerError, "DATABASE_ERROR", "A database error occurred", err)
}

// ErrExternalServiceError creates an external service error
func ErrExternalServiceError(service string, err error) *AppError {
	return NewAppError(http.StatusServiceUnavailable, "EXTERNAL_SERVICE_ERROR", fmt.Sprintf("Failed to communicate with %s", service), err)
};