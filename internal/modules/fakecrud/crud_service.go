package fakecrud

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Custom errors
var (
	ErrPostNotFound    = errors.New("post not found")
	ErrUnauthorized    = errors.New("unauthorized to perform this action")
	ErrInvalidStatus   = errors.New("invalid post status")
	ErrDuplicateSlug   = errors.New("post with this slug already exists")
	ErrEmptyTitle      = errors.New("post title cannot be empty")
	ErrEmptyContent    = errors.New("post content cannot be empty")
)

// CrudService handles business logic for posts
type CrudService struct {
	store *CrudStore
}

// NewCrudService creates a new CrudService
func NewCrudService(store *CrudStore) *CrudService {
	return &CrudService{
		store: store,
	}
}

// ============================================================================
// Post CRUD Operations
// ============================================================================

// CreatePost creates a new post
func (s *CrudService) CreatePost(authorID uuid.UUID, req *CreatePostRequest) (*PostResponse, error) {
	// Validate
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}
	
	// Set default status if not provided
	status := req.Status
	if status == "" {
		status = "draft"
	}
	
	// Create post model
	post := &Post{
		Title:         req.Title,
		Content:       req.Content,
		Excerpt:       req.Excerpt,
		Status:        status,
		AuthorID:      authorID,
		Tags:          strings.Join(req.Tags, ","),
		FeaturedImage: req.FeaturedImage,
	}
	
	// Set published_at if status is published
	if status == "published" {
		now := time.Now()
		post.PublishedAt = &now
	}
	
	// Create in database
	if err := s.store.CreatePost(post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}
	
	// Retrieve and return
	return s.GetPost(post.ID)
}

// GetPost retrieves a post by ID
func (s *CrudService) GetPost(id uuid.UUID) (*PostResponse, error) {
	post, err := s.store.GetPostByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	
	return s.toPostResponse(post), nil
}

// GetPostBySlug retrieves a post by slug
func (s *CrudService) GetPostBySlug(slug string) (*PostResponse, error) {
	post, err := s.store.GetPostBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	
	return s.toPostResponse(post), nil
}

// UpdatePost updates an existing post
func (s *CrudService) UpdatePost(id, userID uuid.UUID, req *UpdatePostRequest) (*PostResponse, error) {
	// Get existing post
	post, err := s.store.GetPostByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	
	// Check authorization (only author can update)
	if post.AuthorID != userID {
		return nil, ErrUnauthorized
	}
	
	// Apply updates
	if req.Title != nil {
		post.Title = *req.Title
	}
	if req.Content != nil {
		post.Content = *req.Content
	}
	if req.Excerpt != nil {
		post.Excerpt = *req.Excerpt
	}
	if req.Status != nil {
		// Handle status change
		if *req.Status == "published" && post.Status != "published" {
			now := time.Now()
			post.PublishedAt = &now
		}
		post.Status = *req.Status
	}
	if req.Tags != nil {
		post.Tags = strings.Join(req.Tags, ",")
	}
	if req.FeaturedImage != nil {
		post.FeaturedImage = *req.FeaturedImage
	}
	
	// Update in database
	if err := s.store.UpdatePost(post); err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}
	
	return s.GetPost(id)
}

// DeletePost deletes a post
func (s *CrudService) DeletePost(id, userID uuid.UUID) error {
	// Get existing post
	post, err := s.store.GetPostByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPostNotFound
		}
		return fmt.Errorf("failed to get post: %w", err)
	}
	
	// Check authorization (only author can delete)
	if post.AuthorID != userID {
		return ErrUnauthorized
	}
	
	// Delete post
	if err := s.store.DeletePost(id); err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	
	return nil
}

// ============================================================================
// List & Search Operations
// ============================================================================

// ListPosts retrieves posts with pagination and filtering
func (s *CrudService) ListPosts(query SearchPostsQuery) ([]PostListItem, int64, error) {
	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 20
	}
	
	posts, total, err := s.store.ListPosts(query)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list posts: %w", err)
	}
	
	// Convert to response DTOs
	items := make([]PostListItem, len(posts))
	for i, post := range posts {
		items[i] = s.toPostListItem(&post)
	}
	
	return items, total, nil
}

// SearchPosts searches posts by query
func (s *CrudService) SearchPosts(query SearchPostsQuery) ([]PostListItem, int64, error) {
	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 20
	}
	
	posts, total, err := s.store.SearchPosts(query)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search posts: %w", err)
	}
	
	// Convert to response DTOs
	items := make([]PostListItem, len(posts))
	for i, post := range posts {
		items[i] = s.toPostListItem(&post)
	}
	
	return items, total, nil
}

// ============================================================================
// Additional Operations
// ============================================================================

// ViewPost increments view count and returns post
func (s *CrudService) ViewPost(id uuid.UUID) (*PostResponse, error) {
	// Increment view count
	if err := s.store.IncrementViewCount(id); err != nil {
		// Log error but don't fail the request
		fmt.Printf("failed to increment view count: %v\n", err)
	}
	
	// Return post
	return s.GetPost(id)
}

// GetPostStats retrieves post statistics
func (s *CrudService) GetPostStats() (*PostStats, error) {
	return s.store.GetPostStats()
}

// GetRecentPosts retrieves recent published posts
func (s *CrudService) GetRecentPosts(limit int) ([]PostListItem, error) {
	if limit < 1 || limit > 50 {
		limit = 10
	}
	
	posts, err := s.store.GetRecentPosts(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent posts: %w", err)
	}
	
	items := make([]PostListItem, len(posts))
	for i, post := range posts {
		items[i] = s.toPostListItem(&post)
	}
	
	return items, nil
}

// GetPopularPosts retrieves popular posts by view count
func (s *CrudService) GetPopularPosts(limit int) ([]PostListItem, error) {
	if limit < 1 || limit > 50 {
		limit = 10
	}
	
	posts, err := s.store.GetPopularPosts(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular posts: %w", err)
	}
	
	items := make([]PostListItem, len(posts))
	for i, post := range posts {
		items[i] = s.toPostListItem(&post)
	}
	
	return items, nil
}

// GetPostsByAuthor retrieves posts by a specific author
func (s *CrudService) GetPostsByAuthor(authorID uuid.UUID, page, pageSize int) ([]PostListItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	
	posts, total, err := s.store.GetPostsByAuthor(authorID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get author posts: %w", err)
	}
	
	items := make([]PostListItem, len(posts))
	for i, post := range posts {
		items[i] = s.toPostListItem(&post)
	}
	
	return items, total, nil
}

// ============================================================================
// Validation
// ============================================================================

// validateCreateRequest validates create post request
func (s *CrudService) validateCreateRequest(req *CreatePostRequest) error {
	if strings.TrimSpace(req.Title) == "" {
		return ErrEmptyTitle
	}
	if strings.TrimSpace(req.Content) == "" {
		return ErrEmptyContent
	}
	if req.Status != "" && req.Status != "draft" && req.Status != "published" {
		return ErrInvalidStatus
	}
	return nil
}

// ============================================================================
// Conversion Helpers
// ============================================================================

// toPostResponse converts Post model to PostResponse DTO
func (s *CrudService) toPostResponse(post *Post) *PostResponse {
	return &PostResponse{
		ID:            post.ID,
		Title:         post.Title,
		Slug:          post.Slug,
		Content:       post.Content,
		Excerpt:       post.Excerpt,
		Status:        post.Status,
		PublishedAt:   post.PublishedAt,
		Author:        s.toAuthorInfo(&post.Author),
		Tags:          s.parseTags(post.Tags),
		ViewCount:     post.ViewCount,
		FeaturedImage: post.FeaturedImage,
		CreatedAt:     post.CreatedAt,
		UpdatedAt:     post.UpdatedAt,
	}
}

// toPostListItem converts Post model to PostListItem DTO
func (s *CrudService) toPostListItem(post *Post) PostListItem {
	return PostListItem{
		ID:            post.ID,
		Title:         post.Title,
		Slug:          post.Slug,
		Excerpt:       post.Excerpt,
		Status:        post.Status,
		PublishedAt:   post.PublishedAt,
		Author:        s.toAuthorInfo(&post.Author),
		Tags:          s.parseTags(post.Tags),
		ViewCount:     post.ViewCount,
		FeaturedImage: post.FeaturedImage,
		CreatedAt:     post.CreatedAt,
	}
}

// toAuthorInfo converts User model to AuthorInfo DTO
func (s *CrudService) toAuthorInfo(author *User) AuthorInfo {
	return AuthorInfo{
		ID:        author.ID,
		Email:     author.Email,
		FirstName: author.FirstName,
		LastName:  author.LastName,
		AvatarURL: author.AvatarURL,
	}
}

// parseTags converts comma-separated tags string to array
func (s *CrudService) parseTags(tagsStr string) []string {
	if tagsStr == "" {
		return []string{}
	}
	tags := strings.Split(tagsStr, ",")
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		if trimmed := strings.TrimSpace(tag); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}