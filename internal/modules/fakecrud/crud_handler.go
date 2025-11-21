package fakecrud

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CrudHandler handles HTTP requests for posts
type CrudHandler struct {
	service *CrudService
}

// NewCrudHandler creates a new CrudHandler
func NewCrudHandler(service *CrudService) *CrudHandler {
	return &CrudHandler{
		service: service,
	}
}

// ============================================================================
// Helper Functions for Auth and Responses
// ============================================================================

// getCurrentUserID extracts the current user ID from context
// This assumes auth middleware has set "user_id" in context
func getCurrentUserID(c *gin.Context) (uuid.UUID, error) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, errors.New("user not authenticated")
	}
	
	userID, ok := userIDInterface.(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("invalid user ID type")
	}
	
	return userID, nil
}

// successResponse sends a successful JSON response
func successResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

// createdResponse sends a 201 Created response
func createdResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    data,
	})
}

// paginatedResponse sends a paginated response
func paginatedResponse(c *gin.Context, data interface{}, total int64, page, pageSize int) {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
		"meta": gin.H{
			"total":        total,
			"page":         page,
			"page_size":    pageSize,
			"total_pages":  totalPages,
			"has_next":     page < totalPages,
			"has_previous": page > 1,
		},
	})
}

// errorResponse sends an error JSON response
func errorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, gin.H{
		"success": false,
		"error": gin.H{
			"message": message,
			"code":    http.StatusText(statusCode),
		},
	})
}

// validationError sends a 422 validation error response
func validationError(c *gin.Context, err error) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{
		"success": false,
		"error": gin.H{
			"message": "Validation failed",
			"details": err.Error(),
		},
	})
}

// ============================================================================
// POST Endpoints
// ============================================================================

// CreatePost creates a new blog post
// @Summary      Create post
// @Description  Create a new blog post (authenticated users only)
// @Tags         posts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreatePostRequest  true  "Post details"
// @Success      201      {object}  map[string]interface{}  "success response with PostResponse data"
// @Failure      400      {object}  map[string]interface{}  "error response"
// @Failure      401      {object}  map[string]interface{}  "error response"
// @Failure      422      {object}  map[string]interface{}  "error response"
// @Failure      500      {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts [post]
func (h *CrudHandler) CreatePost(c *gin.Context) {
	// Get current user
	userID, err := getCurrentUserID(c)
	if err != nil {
		errorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	
	// Parse request
	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError(c, err)
		return
	}
	
	// Create post
	post, err := h.service.CreatePost(userID, &req)
	if err != nil {
		switch err {
		case ErrEmptyTitle, ErrEmptyContent, ErrInvalidStatus:
			errorResponse(c, http.StatusBadRequest, err.Error())
		default:
			errorResponse(c, http.StatusInternalServerError, "Failed to create post")
		}
		return
	}
	
	createdResponse(c, post)
}

// ============================================================================
// GET Endpoints
// ============================================================================

// ListPosts retrieves a paginated list of posts
// @Summary      List posts
// @Description  Get paginated list of posts with optional filters
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        page       query     int     false  "Page number"           default(1)
// @Param        page_size  query     int     false  "Items per page"        default(20)
// @Param        status     query     string  false  "Filter by status"      Enums(draft, published, archived)
// @Param        tag        query     string  false  "Filter by tag"
// @Param        author_id  query     string  false  "Filter by author UUID"
// @Param        sort_by    query     string  false  "Sort field"            Enums(created_at, published_at, title, view_count)
// @Param        sort_dir   query     string  false  "Sort direction"        Enums(asc, desc)
// @Success      200        {object}  map[string]interface{}  "paginated response with PostListItem array"
// @Failure      500        {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts [get]
func (h *CrudHandler) ListPosts(c *gin.Context) {
	query := h.parseSearchQuery(c)
	posts, total, err := h.service.ListPosts(query)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to list posts")
		return
	}
	paginatedResponse(c, posts, total, query.Page, query.PageSize)
}

// GetPost retrieves a single post by ID
// @Summary      Get post
// @Description  Get a single post by ID and increment view count
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Post ID (UUID)"
// @Success      200  {object}  map[string]interface{}  "success response with PostResponse data"
// @Failure      400  {object}  map[string]interface{}  "error response"
// @Failure      404  {object}  map[string]interface{}  "error response"
// @Failure      500  {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/{id} [get]
func (h *CrudHandler) GetPost(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	post, err := h.service.ViewPost(postID)
	if err != nil {
		if errors.Is(err, ErrPostNotFound) {
			errorResponse(c, http.StatusNotFound, "Post not found")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "Failed to get post")
		return
	}
	
	successResponse(c, post)
}

// GetPostBySlug retrieves a single post by slug
// @Summary      Get post by slug
// @Description  Get a single post by its URL slug
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        slug  path      string  true  "Post slug"
// @Success      200   {object}  map[string]interface{}  "success response with PostResponse data"
// @Failure      404   {object}  map[string]interface{}  "error response"
// @Failure      500   {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/slug/{slug} [get]
func (h *CrudHandler) GetPostBySlug(c *gin.Context) {
	slug := c.Param("slug")
	post, err := h.service.GetPostBySlug(slug)
	if err != nil {
		if errors.Is(err, ErrPostNotFound) {
			errorResponse(c, http.StatusNotFound, "Post not found")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "Failed to get post")
		return
	}
	successResponse(c, post)
}

// SearchPosts searches posts by query
// @Summary      Search posts
// @Description  Search posts by title, content, excerpt, or tags
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        q          query     string  true   "Search query"
// @Param        page       query     int     false  "Page number"           default(1)
// @Param        page_size  query     int     false  "Items per page"        default(20)
// @Param        status     query     string  false  "Filter by status"      Enums(draft, published, archived)
// @Param        tag        query     string  false  "Filter by tag"
// @Param        author_id  query     string  false  "Filter by author UUID"
// @Param        sort_by    query     string  false  "Sort field"            Enums(created_at, published_at, title, view_count)
// @Param        sort_dir   query     string  false  "Sort direction"        Enums(asc, desc)
// @Success      200        {object}  map[string]interface{}  "paginated response with PostListItem array"
// @Failure      400        {object}  map[string]interface{}  "error response"
// @Failure      500        {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/search [get]
func (h *CrudHandler) SearchPosts(c *gin.Context) {
	query := h.parseSearchQuery(c)
	if query.Query == "" {
		errorResponse(c, http.StatusBadRequest, "Search query is required")
		return
	}
	
	posts, total, err := h.service.SearchPosts(query)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to search posts")
		return
	}
	paginatedResponse(c, posts, total, query.Page, query.PageSize)
}

// ============================================================================
// PUT/PATCH Endpoints
// ============================================================================

// UpdatePost updates an existing post
// @Summary      Update post
// @Description  Update an existing post (only author can update)
// @Tags         posts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string             true  "Post ID (UUID)"
// @Param        request  body      UpdatePostRequest  true  "Updated post details"
// @Success      200      {object}  map[string]interface{}  "success response with PostResponse data"
// @Failure      400      {object}  map[string]interface{}  "error response"
// @Failure      401      {object}  map[string]interface{}  "error response"
// @Failure      403      {object}  map[string]interface{}  "error response"
// @Failure      404      {object}  map[string]interface{}  "error response"
// @Failure      422      {object}  map[string]interface{}  "error response"
// @Failure      500      {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/{id} [put]
func (h *CrudHandler) UpdatePost(c *gin.Context) {
	userID, err := getCurrentUserID(c)
	if err != nil {
		errorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	
	postID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	var req UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError(c, err)
		return
	}
	
	post, err := h.service.UpdatePost(postID, userID, &req)
	if err != nil {
		switch err {
		case ErrPostNotFound:
			errorResponse(c, http.StatusNotFound, "Post not found")
		case ErrUnauthorized:
			errorResponse(c, http.StatusForbidden, "You are not authorized to update this post")
		case ErrInvalidStatus:
			errorResponse(c, http.StatusBadRequest, "Invalid status")
		default:
			errorResponse(c, http.StatusInternalServerError, "Failed to update post")
		}
		return
	}
	
	successResponse(c, post)
}

// ============================================================================
// DELETE Endpoints
// ============================================================================

// DeletePost deletes a post
// @Summary      Delete post
// @Description  Delete a post (only author can delete)
// @Tags         posts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Post ID (UUID)"
// @Success      200  {object}  map[string]interface{}  "success response with message"
// @Failure      400  {object}  map[string]interface{}  "error response"
// @Failure      401  {object}  map[string]interface{}  "error response"
// @Failure      403  {object}  map[string]interface{}  "error response"
// @Failure      404  {object}  map[string]interface{}  "error response"
// @Failure      500  {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/{id} [delete]
func (h *CrudHandler) DeletePost(c *gin.Context) {
	userID, err := getCurrentUserID(c)
	if err != nil {
		errorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	
	postID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid post ID")
		return
	}
	
	if err := h.service.DeletePost(postID, userID); err != nil {
		switch err {
		case ErrPostNotFound:
			errorResponse(c, http.StatusNotFound, "Post not found")
		case ErrUnauthorized:
			errorResponse(c, http.StatusForbidden, "You are not authorized to delete this post")
		default:
			errorResponse(c, http.StatusInternalServerError, "Failed to delete post")
		}
		return
	}
	
	successResponse(c, gin.H{"message": "Post deleted successfully"})
}

// ============================================================================
// Additional Endpoints
// ============================================================================

// GetPostStats retrieves post statistics
// @Summary      Get post statistics
// @Description  Get overall post statistics (total, published, drafts, views)
// @Tags         posts
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "success response with PostStats data"
// @Failure      500  {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/stats [get]
func (h *CrudHandler) GetPostStats(c *gin.Context) {
	stats, err := h.service.GetPostStats()
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to get post statistics")
		return
	}
	successResponse(c, stats)
}

// GetRecentPosts retrieves recent published posts
// @Summary      Get recent posts
// @Description  Get the most recently published posts
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        limit  query     int  false  "Number of posts to return"  default(10)
// @Success      200    {object}  map[string]interface{}  "success response with PostListItem array"
// @Failure      500    {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/recent [get]
func (h *CrudHandler) GetRecentPosts(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}
	
	posts, err := h.service.GetRecentPosts(limit)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to get recent posts")
		return
	}
	successResponse(c, posts)
}

// GetPopularPosts retrieves popular posts by view count
// @Summary      Get popular posts
// @Description  Get the most viewed posts
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        limit  query     int  false  "Number of posts to return"  default(10)
// @Success      200    {object}  map[string]interface{}  "success response with PostListItem array"
// @Failure      500    {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/popular [get]
func (h *CrudHandler) GetPopularPosts(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}
	
	posts, err := h.service.GetPopularPosts(limit)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to get popular posts")
		return
	}
	successResponse(c, posts)
}

// GetAuthorPosts retrieves posts by a specific author
// @Summary      Get author posts
// @Description  Get all posts by a specific author
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        author_id  path      string  true   "Author ID (UUID)"
// @Param        page       query     int     false  "Page number"      default(1)
// @Param        page_size  query     int     false  "Items per page"   default(20)
// @Success      200        {object}  map[string]interface{}  "paginated response with PostListItem array"
// @Failure      400        {object}  map[string]interface{}  "error response"
// @Failure      500        {object}  map[string]interface{}  "error response"
// @Router       /api/v1/posts/author/{author_id} [get]
func (h *CrudHandler) GetAuthorPosts(c *gin.Context) {
	authorID, err := uuid.Parse(c.Param("author_id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "Invalid author ID")
		return
	}
	
	page := 1
	pageSize := 20
	
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	
	if sizeStr := c.Query("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}
	
	posts, total, err := h.service.GetPostsByAuthor(authorID, page, pageSize)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "Failed to get author posts")
		return
	}
	
	paginatedResponse(c, posts, total, page, pageSize)
}

// ============================================================================
// Helper Functions
// ============================================================================

// parseSearchQuery parses query parameters into SearchPostsQuery
func (h *CrudHandler) parseSearchQuery(c *gin.Context) SearchPostsQuery {
	query := DefaultSearchQuery()
	
	query.Query = c.Query("q")
	query.Status = c.Query("status")
	query.Tag = c.Query("tag")
	query.AuthorID = c.Query("author_id")
	
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			query.Page = p
		}
	}
	
	if sizeStr := c.Query("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			query.PageSize = s
		}
	}
	
	if sortBy := c.Query("sort_by"); sortBy != "" {
		query.SortBy = sortBy
	}
	
	if sortDir := c.Query("sort_dir"); sortDir != "" {
		query.SortDir = sortDir
	}
	
	return query
}