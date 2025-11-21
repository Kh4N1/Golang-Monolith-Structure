package fakecrud

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"gorm.io/gorm"
)

// CrudStore handles database operations for posts
type CrudStore struct {
	db *gorm.DB
}

// NewCrudStore creates a new CrudStore
func NewCrudStore(db *gorm.DB) *CrudStore {
	return &CrudStore{db: db}
}

// ============================================================================
// Post CRUD Operations
// ============================================================================

// CreatePost creates a new post (WITH TRANSACTION)
func (s *CrudStore) CreatePost(post *Post) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Generate slug from title
		post.Slug = s.generateUniqueSlugTx(tx, post.Title, uuid.Nil)
		
		if err := tx.Create(post).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetPostByID retrieves a post by ID with author information (READ-ONLY)
func (s *CrudStore) GetPostByID(id uuid.UUID) (*Post, error) {
	var post Post
	if err := s.db.Preload("Author").First(&post, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// GetPostBySlug retrieves a post by slug with author information (READ-ONLY)
func (s *CrudStore) GetPostBySlug(slug string) (*Post, error) {
	var post Post
	if err := s.db.Preload("Author").First(&post, "slug = ?", slug).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// UpdatePost updates an existing post (WITH TRANSACTION)
func (s *CrudStore) UpdatePost(post *Post) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// If title changed, regenerate slug
		var existingPost Post
		if err := tx.First(&existingPost, "id = ?", post.ID).Error; err != nil {
			return err
		}
		
		if existingPost.Title != post.Title {
			post.Slug = s.generateUniqueSlugTx(tx, post.Title, post.ID)
		}
		
		if err := tx.Save(post).Error; err != nil {
			return err
		}
		return nil
	})
}

// DeletePost soft deletes a post (WITH TRANSACTION)
func (s *CrudStore) DeletePost(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&Post{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// ============================================================================
// List & Search Operations (READ-ONLY)
// ============================================================================

// ListPosts retrieves posts with pagination and filtering
func (s *CrudStore) ListPosts(query SearchPostsQuery) ([]Post, int64, error) {
	var posts []Post
	var total int64
	
	// Build base query
	db := s.db.Model(&Post{}).Preload("Author")
	
	// Apply filters
	db = s.applyFilters(db, query)
	
	// Count total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// Apply sorting
	db = s.applySorting(db, query)
	
	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := db.Offset(offset).Limit(query.PageSize).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	
	return posts, total, nil
}

// SearchPosts searches posts by title, content, or tags
func (s *CrudStore) SearchPosts(query SearchPostsQuery) ([]Post, int64, error) {
	var posts []Post
	var total int64
	
	// Build search query
	db := s.db.Model(&Post{}).Preload("Author")
	
	// Full-text search
	if query.Query != "" {
		searchPattern := "%" + query.Query + "%"
		db = db.Where("title ILIKE ? OR content ILIKE ? OR excerpt ILIKE ? OR tags ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
	}
	
	// Apply additional filters
	db = s.applyFilters(db, query)
	
	// Count total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// Apply sorting
	db = s.applySorting(db, query)
	
	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := db.Offset(offset).Limit(query.PageSize).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	
	return posts, total, nil
}

// ============================================================================
// Statistics & Analytics (READ-ONLY)
// ============================================================================

// GetPostStats retrieves post statistics
func (s *CrudStore) GetPostStats() (*PostStats, error) {
	var stats PostStats
	
	// Total posts
	if err := s.db.Model(&Post{}).Count(&stats.TotalPosts).Error; err != nil {
		return nil, err
	}
	
	// Published posts
	if err := s.db.Model(&Post{}).Where("status = ?", "published").Count(&stats.PublishedPosts).Error; err != nil {
		return nil, err
	}
	
	// Draft posts
	if err := s.db.Model(&Post{}).Where("status = ?", "draft").Count(&stats.DraftPosts).Error; err != nil {
		return nil, err
	}
	
	// Total views
	type Result struct {
		TotalViews int
	}
	var result Result
	if err := s.db.Model(&Post{}).Select("COALESCE(SUM(view_count), 0) as total_views").Scan(&result).Error; err != nil {
		return nil, err
	}
	stats.TotalViews = result.TotalViews
	
	return &stats, nil
}

// IncrementViewCount increments the view count for a post (WITH TRANSACTION)
func (s *CrudStore) IncrementViewCount(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Post{}).Where("id = ?", id).UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetRecentPosts retrieves the most recent posts (READ-ONLY)
func (s *CrudStore) GetRecentPosts(limit int) ([]Post, error) {
	var posts []Post
	if err := s.db.Preload("Author").
		Where("status = ?", "published").
		Order("published_at DESC").
		Limit(limit).
		Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// GetPopularPosts retrieves the most viewed posts (READ-ONLY)
func (s *CrudStore) GetPopularPosts(limit int) ([]Post, error) {
	var posts []Post
	if err := s.db.Preload("Author").
		Where("status = ?", "published").
		Order("view_count DESC").
		Limit(limit).
		Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// GetPostsByAuthor retrieves all posts by a specific author (READ-ONLY)
func (s *CrudStore) GetPostsByAuthor(authorID uuid.UUID, page, pageSize int) ([]Post, int64, error) {
	var posts []Post
	var total int64
	
	db := s.db.Model(&Post{}).Where("author_id = ?", authorID)
	
	// Count total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// Get posts
	offset := (page - 1) * pageSize
	if err := db.Preload("Author").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	
	return posts, total, nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// applyFilters applies search filters to the query
func (s *CrudStore) applyFilters(db *gorm.DB, query SearchPostsQuery) *gorm.DB {
	// Filter by status
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	
	// Filter by tag
	if query.Tag != "" {
		db = db.Where("tags ILIKE ?", "%"+query.Tag+"%")
	}
	
	// Filter by author
	if query.AuthorID != "" {
		if authorUUID, err := uuid.Parse(query.AuthorID); err == nil {
			db = db.Where("author_id = ?", authorUUID)
		}
	}
	
	return db
}

// applySorting applies sorting to the query
func (s *CrudStore) applySorting(db *gorm.DB, query SearchPostsQuery) *gorm.DB {
	sortBy := query.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	
	sortDir := query.SortDir
	if sortDir == "" {
		sortDir = "desc"
	}
	
	orderClause := fmt.Sprintf("%s %s", sortBy, strings.ToUpper(sortDir))
	return db.Order(orderClause)
}

// generateUniqueSlug generates a unique slug from a title (uses db, not transaction-safe)
func (s *CrudStore) generateUniqueSlug(title string, excludeID uuid.UUID) string {
	return s.generateUniqueSlugTx(s.db, title, excludeID)
}

// generateUniqueSlugTx generates a unique slug from a title (transaction-safe version)
func (s *CrudStore) generateUniqueSlugTx(tx *gorm.DB, title string, excludeID uuid.UUID) string {
	baseSlug := slug.Make(title)
	uniqueSlug := baseSlug
	counter := 1
	
	for {
		var count int64
		query := tx.Model(&Post{}).Where("slug = ?", uniqueSlug)
		
		// Exclude current post ID when updating
		if excludeID != uuid.Nil {
			query = query.Where("id != ?", excludeID)
		}
		
		query.Count(&count)
		
		if count == 0 {
			break
		}
		
		uniqueSlug = fmt.Sprintf("%s-%d", baseSlug, counter)
		counter++
	}
	
	return uniqueSlug
}

// PublishPost publishes a draft post (WITH TRANSACTION)
func (s *CrudStore) PublishPost(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&Post{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":       "published",
				"published_at": now,
			}).Error; err != nil {
			return err
		}
		return nil
	})
}

// UnpublishPost unpublishes a post (WITH TRANSACTION)
func (s *CrudStore) UnpublishPost(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Post{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":       "draft",
				"published_at": nil,
			}).Error; err != nil {
			return err
		}
		return nil
	})
}

// ArchivePost archives a post (WITH TRANSACTION)
func (s *CrudStore) ArchivePost(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Post{}).
			Where("id = ?", id).
			Update("status", "archived").Error; err != nil {
			return err
		}
		return nil
	})
}