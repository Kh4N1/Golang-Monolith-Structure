package jsonutil

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================================================
// Standard Response Structures
// ============================================================================

// SuccessResponse represents a standardized success response
type SuccessResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

// PaginatedResponse represents a paginated list response
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
	RequestID  string      `json:"request_id,omitempty"`
}

// Pagination contains pagination metadata
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
	TotalItems int64 `json:"total_items"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// ListResponse represents a simple list response without pagination
type ListResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data"`
	Count     int         `json:"count"`
	RequestID string      `json:"request_id,omitempty"`
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// ============================================================================
// Response Helpers
// ============================================================================

// Success sends a standardized success response
func Success(c *gin.Context, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Data:    data,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// SuccessWithMessage sends a success response with a custom message
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// Created sends a 201 Created response
func Created(c *gin.Context, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Message: "Resource created successfully",
		Data:    data,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusCreated, response)
}

// Updated sends a success response for update operations
func Updated(c *gin.Context, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Message: "Resource updated successfully",
		Data:    data,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// Deleted sends a success response for delete operations
func Deleted(c *gin.Context) {
	response := MessageResponse{
		Success: true,
		Message: "Resource deleted successfully",
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// NoContent sends a 204 No Content response
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Message sends a simple message response
func Message(c *gin.Context, message string) {
	response := MessageResponse{
		Success: true,
		Message: message,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// List sends a list response
func List(c *gin.Context, data interface{}, count int) {
	response := ListResponse{
		Success: true,
		Data:    data,
		Count:   count,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// Paginated sends a paginated response
func Paginated(c *gin.Context, data interface{}, page, pageSize int, totalItems int64) {
	totalPages := int((totalItems + int64(pageSize) - 1) / int64(pageSize))
	
	pagination := Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		TotalItems: totalItems,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
	
	response := PaginatedResponse{
		Success:    true,
		Data:       data,
		Pagination: pagination,
	}
	
	if reqID, exists := c.Get("request_id"); exists {
		response.RequestID = toString(reqID)
	}
	
	c.JSON(http.StatusOK, response)
}

// ============================================================================
// Request Body Parsing
// ============================================================================

// ParseJSON parses JSON from request body into the provided struct
// Returns error if parsing fails
func ParseJSON(c *gin.Context, target interface{}) error {
	if err := c.ShouldBindJSON(target); err != nil {
		return err
	}
	return nil
}

// MustParseJSON parses JSON and panics on error (use with recovery middleware)
func MustParseJSON(c *gin.Context, target interface{}) {
	if err := c.ShouldBindJSON(target); err != nil {
		panic(err)
	}
}

// ParseJSONFromReader parses JSON from an io.Reader
func ParseJSONFromReader(r io.Reader, target interface{}) error {
	decoder := json.NewDecoder(r)
	return decoder.Decode(target)
}

// ============================================================================
// Query Parameter Helpers
// ============================================================================

// GetQueryInt retrieves an integer query parameter with a default value
func GetQueryInt(c *gin.Context, key string, defaultValue int) int {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}
	
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// GetQueryInt64 retrieves an int64 query parameter with a default value
func GetQueryInt64(c *gin.Context, key string, defaultValue int64) int64 {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}
	
	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// GetQueryBool retrieves a boolean query parameter with a default value
func GetQueryBool(c *gin.Context, key string, defaultValue bool) bool {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}
	
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// GetQueryString retrieves a string query parameter with a default value
func GetQueryString(c *gin.Context, key string, defaultValue string) string {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// GetQueryStringArray retrieves a string array from query parameters
// Supports both ?tags=tag1&tags=tag2 and ?tags=tag1,tag2
func GetQueryStringArray(c *gin.Context, key string) []string {
	return c.QueryArray(key)
}

// ============================================================================
// Pagination Helpers
// ============================================================================

// PaginationParams holds pagination parameters
type PaginationParams struct {
	Page     int
	PageSize int
	Offset   int
}

// GetPaginationParams extracts and validates pagination parameters from query
// Default: page=1, pageSize=20, maxPageSize=100
func GetPaginationParams(c *gin.Context) PaginationParams {
	return GetPaginationParamsWithDefaults(c, 1, 20, 100)
}

// GetPaginationParamsWithDefaults extracts pagination params with custom defaults
func GetPaginationParamsWithDefaults(c *gin.Context, defaultPage, defaultPageSize, maxPageSize int) PaginationParams {
	page := GetQueryInt(c, "page", defaultPage)
	pageSize := GetQueryInt(c, "page_size", defaultPageSize)
	
	// Validate page
	if page < 1 {
		page = 1
	}
	
	// Validate page size
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	
	// Calculate offset
	offset := (page - 1) * pageSize
	
	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
		Offset:   offset,
	}
}

// ============================================================================
// Sorting and Filtering Helpers
// ============================================================================

// SortParams holds sorting parameters
type SortParams struct {
	SortBy    string
	SortOrder string // "asc" or "desc"
}

// GetSortParams extracts sorting parameters from query
func GetSortParams(c *gin.Context, defaultSortBy string) SortParams {
	sortBy := GetQueryString(c, "sort_by", defaultSortBy)
	sortOrder := GetQueryString(c, "sort_order", "asc")
	
	// Normalize sort order
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "asc"
	}
	
	return SortParams{
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}
}

// FilterParams holds common filter parameters
type FilterParams struct {
	Search    string
	Status    string
	StartDate *time.Time
	EndDate   *time.Time
}

// GetFilterParams extracts common filter parameters
func GetFilterParams(c *gin.Context) FilterParams {
	params := FilterParams{
		Search: GetQueryString(c, "search", ""),
		Status: GetQueryString(c, "status", ""),
	}
	
	// Parse date filters
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			params.StartDate = &startDate
		}
	}
	
	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			params.EndDate = &endDate
		}
	}
	
	return params
}

// ============================================================================
// JSON Utilities
// ============================================================================

// ToJSON converts an object to JSON string
func ToJSON(v interface{}) (string, error) {
	bytes, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// ToPrettyJSON converts an object to pretty-printed JSON string
func ToPrettyJSON(v interface{}) (string, error) {
	bytes, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// FromJSON parses JSON string into target
func FromJSON(jsonStr string, target interface{}) error {
	return json.Unmarshal([]byte(jsonStr), target)
}

// Clone creates a deep copy of an object via JSON marshaling
// Note: This is not the most efficient method, but works for most cases
func Clone(src interface{}, dest interface{}) error {
	bytes, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(bytes, dest)
}

// ============================================================================
// Helper Functions
// ============================================================================

// toString converts an interface{} to string
func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	
	switch val := v.(type) {
	case string:
		return val
	case int, int8, int16, int32, int64:
		return strconv.FormatInt(toInt64(val), 10)
	case uint, uint8, uint16, uint32, uint64:
		return strconv.FormatUint(toUint64(val), 10)
	case float32, float64:
		return strconv.FormatFloat(toFloat64(val), 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	default:
		return ""
	}
}

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case int:
		return int64(val)
	case int8:
		return int64(val)
	case int16:
		return int64(val)
	case int32:
		return int64(val)
	case int64:
		return val
	default:
		return 0
	}
}

func toUint64(v interface{}) uint64 {
	switch val := v.(type) {
	case uint:
		return uint64(val)
	case uint8:
		return uint64(val)
	case uint16:
		return uint64(val)
	case uint32:
		return uint64(val)
	case uint64:
		return val
	default:
		return 0
	}
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float32:
		return float64(val)
	case float64:
		return val
	default:
		return 0
	}
}

// ============================================================================
// Request Context Helpers
// ============================================================================

// SetRequestID sets a request ID in the context
func SetRequestID(c *gin.Context, requestID string) {
	c.Set("request_id", requestID)
}

// GetRequestID retrieves the request ID from context
func GetRequestID(c *gin.Context) string {
	if reqID, exists := c.Get("request_id"); exists {
		return toString(reqID)
	}
	return ""
}

// ============================================================================
// URL Building Helpers
// ============================================================================

// BuildURL constructs a URL with query parameters
func BuildURL(baseURL string, params map[string]string) string {
	if len(params) == 0 {
		return baseURL
	}
	
	url := baseURL + "?"
	first := true
	for key, value := range params {
		if !first {
			url += "&"
		}
		url += key + "=" + value
		first = false
	}
	
	return url
} 