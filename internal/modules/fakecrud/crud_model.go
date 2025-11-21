package fakecrud

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ============================================================================
// Database Model
// ============================================================================

// Post represents a blog post in the database
type Post struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key;" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Title           string         `gorm:"size:255;not null;index"`
	Slug            string         `gorm:"size:255;not null;uniqueIndex"`
	Content         string         `gorm:"type:text;not null"`
	Excerpt         string         `gorm:"size:500"`
	Status          string         `gorm:"size:20;not null;default:'draft';index"` // draft, published, archived
	PublishedAt     *time.Time
	AuthorID        uuid.UUID  `gorm:"type:uuid;not null;index"`
	Author          User       `gorm:"foreignKey:AuthorID"`
	Tags            string     `gorm:"size:500"` // comma-separated tags
	ViewCount       int        `gorm:"default:0"`
	FeaturedImage   string     `gorm:"size:512"`
}

// BeforeCreate will set a UUID before creating a new record
func (p *Post) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return
}

// TableName specifies the table name for GORM
func (Post) TableName() string {
	return "posts"
}

// User is a minimal representation for the author relationship
// This should match your actual User model structure
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;" json:"id"`
	Email     string    `gorm:"type:varchar(255)" json:"email"`
	FirstName string    `gorm:"type:varchar(100)" json:"first_name"`
	LastName  string    `gorm:"type:varchar(100)" json:"last_name"`
	AvatarURL string    `gorm:"type:varchar(512)" json:"avatar_url"`
}

// ============================================================================
// Request DTOs (Input)
// ============================================================================

// CreatePostRequest represents the request to create a new post
type CreatePostRequest struct {
	Title         string   `json:"title" binding:"required,min=3,max=255" example:"My First Blog Post"`
	Content       string   `json:"content" binding:"required,min=10" example:"This is the content of my blog post..."`
	Excerpt       string   `json:"excerpt" binding:"max=500" example:"A short summary"`
	Status        string   `json:"status" binding:"omitempty,oneof=draft published" example:"draft"`
	Tags          []string `json:"tags" binding:"omitempty" example:"golang,api,backend"`
	FeaturedImage string   `json:"featured_image" binding:"omitempty,url" example:"https://example.com/image.jpg"`
}

// UpdatePostRequest represents the request to update an existing post
type UpdatePostRequest struct {
	Title         *string  `json:"title" binding:"omitempty,min=3,max=255" example:"Updated Title"`
	Content       *string  `json:"content" binding:"omitempty,min=10" example:"Updated content..."`
	Excerpt       *string  `json:"excerpt" binding:"omitempty,max=500" example:"Updated excerpt"`
	Status        *string  `json:"status" binding:"omitempty,oneof=draft published archived" example:"published"`
	Tags          []string `json:"tags" binding:"omitempty" example:"golang,rest,crud"`
	FeaturedImage *string  `json:"featured_image" binding:"omitempty,url" example:"https://example.com/new-image.jpg"`
}

// SearchPostsQuery represents query parameters for searching posts
type SearchPostsQuery struct {
	Query    string `form:"q" binding:"omitempty,min=2" example:"golang"`
	Status   string `form:"status" binding:"omitempty,oneof=draft published archived" example:"published"`
	Tag      string `form:"tag" binding:"omitempty" example:"golang"`
	AuthorID string `form:"author_id" binding:"omitempty,uuid" example:"123e4567-e89b-12d3-a456-426614174000"`
	Page     int    `form:"page" binding:"omitempty,min=1" example:"1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100" example:"20"`
	SortBy   string `form:"sort_by" binding:"omitempty,oneof=created_at published_at title view_count" example:"created_at"`
	SortDir  string `form:"sort_dir" binding:"omitempty,oneof=asc desc" example:"desc"`
}

// ============================================================================
// Response DTOs (Output)
// ============================================================================

// PostResponse represents a post in API responses
type PostResponse struct {
	ID            uuid.UUID  `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Title         string     `json:"title" example:"My First Blog Post"`
	Slug          string     `json:"slug" example:"my-first-blog-post"`
	Content       string     `json:"content" example:"This is the content..."`
	Excerpt       string     `json:"excerpt" example:"A short summary"`
	Status        string     `json:"status" example:"published"`
	PublishedAt   *time.Time `json:"published_at,omitempty" example:"2024-11-17T10:00:00Z"`
	Author        AuthorInfo `json:"author"`
	Tags          []string   `json:"tags" example:"golang,api,backend"`
	ViewCount     int        `json:"view_count" example:"42"`
	FeaturedImage string     `json:"featured_image,omitempty" example:"https://example.com/image.jpg"`
	CreatedAt     time.Time  `json:"created_at" example:"2024-11-17T09:00:00Z"`
	UpdatedAt     time.Time  `json:"updated_at" example:"2024-11-17T10:30:00Z"`
}

// PostListItem represents a post in list responses (lighter version)
type PostListItem struct {
	ID            uuid.UUID  `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Title         string     `json:"title" example:"My First Blog Post"`
	Slug          string     `json:"slug" example:"my-first-blog-post"`
	Excerpt       string     `json:"excerpt" example:"A short summary"`
	Status        string     `json:"status" example:"published"`
	PublishedAt   *time.Time `json:"published_at,omitempty" example:"2024-11-17T10:00:00Z"`
	Author        AuthorInfo `json:"author"`
	Tags          []string   `json:"tags" example:"golang,api"`
	ViewCount     int        `json:"view_count" example:"42"`
	FeaturedImage string     `json:"featured_image,omitempty" example:"https://example.com/image.jpg"`
	CreatedAt     time.Time  `json:"created_at" example:"2024-11-17T09:00:00Z"`
}

// AuthorInfo represents minimal author information
type AuthorInfo struct {
	ID        uuid.UUID `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Email     string    `json:"email" example:"author@example.com"`
	FirstName string    `json:"first_name" example:"John"`
	LastName  string    `json:"last_name" example:"Doe"`
	AvatarURL string    `json:"avatar_url,omitempty" example:"https://example.com/avatar.jpg"`
}

// PostStats represents statistics for a post
type PostStats struct {
	TotalPosts      int64 `json:"total_posts" example:"150"`
	PublishedPosts  int64 `json:"published_posts" example:"120"`
	DraftPosts      int64 `json:"draft_posts" example:"30"`
	TotalViews      int   `json:"total_views" example:"5432"`
}

// ============================================================================
// Helper Functions
// ============================================================================

// DefaultSearchQuery returns a search query with default values
func DefaultSearchQuery() SearchPostsQuery {
	return SearchPostsQuery{
		Page:     1,
		PageSize: 20,
		SortBy:   "created_at",
		SortDir:  "desc",
	}
}