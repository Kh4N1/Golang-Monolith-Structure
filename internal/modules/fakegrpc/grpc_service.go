package fakegrpc

import (
	"context"
	"fmt"
	"time"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

// GRPCServiceImpl implements both UserService and PostService
type GRPCServiceImpl struct {
	UnimplementedUserServiceServer
	UnimplementedPostServiceServer
	db *gorm.DB
}

// NewGRPCService creates a new gRPC service instance
func NewGRPCService(db *gorm.DB) *GRPCServiceImpl {
	return &GRPCServiceImpl{
		db: db,
	}
}

// ============================================================================
// User Service Implementation
// ============================================================================

// GetUser retrieves a user by ID
func (s *GRPCServiceImpl) GetUser(ctx context.Context, req *GetUserRequest) (*UserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	userID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID format")
	}

	var user struct {
		ID        uuid.UUID `gorm:"type:uuid"`
		Email     string
		FirstName string
		LastName  string
		AvatarURL string
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	if err := s.db.Table("users").Where("id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to fetch user")
	}

	// Get user roles
	var roles []string
	s.db.Raw(`
		SELECT r.name 
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = ?
	`, userID).Scan(&roles)

	return &UserResponse{
		Id:        user.ID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		AvatarUrl: user.AvatarURL,
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
		Roles:     roles,
	}, nil
}

// ListUsers retrieves a paginated list of users
func (s *GRPCServiceImpl) ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var users []struct {
		ID        uuid.UUID `gorm:"type:uuid"`
		Email     string
		FirstName string
		LastName  string
		AvatarURL string
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	query := s.db.Table("users")

	// Apply search filter if provided
	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get paginated results
	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Find(&users).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to fetch users")
	}

	// Convert to response
	userResponses := make([]*UserResponse, len(users))
	for i, user := range users {
		// Get roles for each user
		var roles []string
		s.db.Raw(`
			SELECT r.name 
			FROM roles r
			JOIN user_roles ur ON r.id = ur.role_id
			WHERE ur.user_id = ?
		`, user.ID).Scan(&roles)

		userResponses[i] = &UserResponse{
			Id:        user.ID.String(),
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			AvatarUrl: user.AvatarURL,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
			Roles:     roles,
		}
	}

	return &ListUsersResponse{
		Users:    userResponses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateUser creates a new user
func (s *GRPCServiceImpl) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	// Check if user already exists
	var count int64
	s.db.Table("users").Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		return nil, status.Error(codes.AlreadyExists, "user with this email already exists")
	}

	userID := uuid.New()
	now := time.Now()

	user := map[string]interface{}{
		"id":         userID,
		"email":      req.Email,
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"avatar_url": req.AvatarUrl,
		"created_at": now,
		"updated_at": now,
		"keycloak_id": uuid.New().String(), // Placeholder
	}

	if err := s.db.Table("users").Create(user).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	return &UserResponse{
		Id:        userID.String(),
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		AvatarUrl: req.AvatarUrl,
		CreatedAt: timestamppb.New(now),
		UpdatedAt: timestamppb.New(now),
		Roles:     []string{},
	}, nil
}

// UpdateUser updates an existing user
func (s *GRPCServiceImpl) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	userID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID format")
	}

	// Check if user exists
	var count int64
	s.db.Table("users").Where("id = ?", userID).Count(&count)
	if count == 0 {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.AvatarUrl != nil {
		updates["avatar_url"] = *req.AvatarUrl
	}

	if err := s.db.Table("users").Where("id = ?", userID).Updates(updates).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	// Return updated user
	return s.GetUser(ctx, &GetUserRequest{Id: req.Id})
}

// DeleteUser deletes a user
func (s *GRPCServiceImpl) DeleteUser(ctx context.Context, req *DeleteUserRequest) (*DeleteUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	userID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID format")
	}

	result := s.db.Table("users").Where("id = ?", userID).Update("deleted_at", time.Now())
	if result.Error != nil {
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	if result.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &DeleteUserResponse{
		Success: true,
		Message: "User deleted successfully",
	}, nil
}

// StreamUsers streams users (server-side streaming)
func (s *GRPCServiceImpl) StreamUsers(req *StreamUsersRequest, stream UserService_StreamUsersServer) error {
	limit := req.Limit
	if limit < 1 || limit > 1000 {
		limit = 100
	}

	var users []struct {
		ID        uuid.UUID `gorm:"type:uuid"`
		Email     string
		FirstName string
		LastName  string
		AvatarURL string
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	if err := s.db.Table("users").Limit(int(limit)).Find(&users).Error; err != nil {
		return status.Error(codes.Internal, "failed to fetch users")
	}

	for _, user := range users {
		// Get roles for each user
		var roles []string
		s.db.Raw(`
			SELECT r.name 
			FROM roles r
			JOIN user_roles ur ON r.id = ur.role_id
			WHERE ur.user_id = ?
		`, user.ID).Scan(&roles)

		userResp := &UserResponse{
			Id:        user.ID.String(),
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			AvatarUrl: user.AvatarURL,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
			Roles:     roles,
		}

		if err := stream.Send(userResp); err != nil {
			return status.Error(codes.Internal, "failed to stream user")
		}

		// Optional: Add small delay for demonstration
		time.Sleep(10 * time.Millisecond)
	}

	return nil
}

// ============================================================================
// Post Service Implementation
// ============================================================================

// GetPost retrieves a post by ID
func (s *GRPCServiceImpl) GetPost(ctx context.Context, req *GetPostRequest) (*PostResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "post ID is required")
	}

	postID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid post ID format")
	}

	var post struct {
		ID            uuid.UUID `gorm:"type:uuid"`
		Title         string
		Slug          string
		Content       string
		Excerpt       string
		Status        string
		PublishedAt   *time.Time
		AuthorID      uuid.UUID
		Tags          string
		ViewCount     int
		FeaturedImage string
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}

	if err := s.db.Table("posts").Where("id = ? AND deleted_at IS NULL", postID).First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		return nil, status.Error(codes.Internal, "failed to fetch post")
	}

	// Get author info
	var author struct {
		ID        uuid.UUID
		Email     string
		FirstName string
		LastName  string
		AvatarURL string
	}
	s.db.Table("users").Where("id = ?", post.AuthorID).First(&author)

	// Parse tags
	tags := []string{}
	if post.Tags != "" {
		tags = splitTags(post.Tags)
	}

	publishedAt := ""
	if post.PublishedAt != nil {
		publishedAt = post.PublishedAt.Format(time.RFC3339)
	}

	return &PostResponse{
		Id:            post.ID.String(),
		Title:         post.Title,
		Slug:          post.Slug,
		Content:       post.Content,
		Excerpt:       post.Excerpt,
		Status:        post.Status,
		PublishedAt:   publishedAt,
		Author: &AuthorInfo{
			Id:        author.ID.String(),
			Email:     author.Email,
			FirstName: author.FirstName,
			LastName:  author.LastName,
			AvatarUrl: author.AvatarURL,
		},
		Tags:          tags,
		ViewCount:     int32(post.ViewCount),
		FeaturedImage: post.FeaturedImage,
		CreatedAt:     timestamppb.New(post.CreatedAt),
		UpdatedAt:     timestamppb.New(post.UpdatedAt),
	}, nil
}

// ListPosts retrieves a paginated list of posts
func (s *GRPCServiceImpl) ListPosts(ctx context.Context, req *ListPostsRequest) (*ListPostsResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := s.db.Table("posts").Where("deleted_at IS NULL")

	// Apply filters
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.AuthorId != "" {
		if authorID, err := uuid.Parse(req.AuthorId); err == nil {
			query = query.Where("author_id = ?", authorID)
		}
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get paginated results
	var posts []struct {
		ID            uuid.UUID `gorm:"type:uuid"`
		Title         string
		Slug          string
		Content       string
		Excerpt       string
		Status        string
		PublishedAt   *time.Time
		AuthorID      uuid.UUID
		Tags          string
		ViewCount     int
		FeaturedImage string
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&posts).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to fetch posts")
	}

	// Convert to response
	postResponses := make([]*PostResponse, len(posts))
	for i, post := range posts {
		// Get author info
		var author struct {
			ID        uuid.UUID
			Email     string
			FirstName string
			LastName  string
			AvatarURL string
		}
		s.db.Table("users").Where("id = ?", post.AuthorID).First(&author)

		tags := []string{}
		if post.Tags != "" {
			tags = splitTags(post.Tags)
		}

		publishedAt := ""
		if post.PublishedAt != nil {
			publishedAt = post.PublishedAt.Format(time.RFC3339)
		}

		postResponses[i] = &PostResponse{
			Id:            post.ID.String(),
			Title:         post.Title,
			Slug:          post.Slug,
			Content:       post.Content,
			Excerpt:       post.Excerpt,
			Status:        post.Status,
			PublishedAt:   publishedAt,
			Author: &AuthorInfo{
				Id:        author.ID.String(),
				Email:     author.Email,
				FirstName: author.FirstName,
				LastName:  author.LastName,
				AvatarUrl: author.AvatarURL,
			},
			Tags:          tags,
			ViewCount:     int32(post.ViewCount),
			FeaturedImage: post.FeaturedImage,
			CreatedAt:     timestamppb.New(post.CreatedAt),
			UpdatedAt:     timestamppb.New(post.UpdatedAt),
		}
	}

	return &ListPostsResponse{
		Posts:    postResponses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreatePost creates a new post
func (s *GRPCServiceImpl) CreatePost(ctx context.Context, req *CreatePostRequest) (*PostResponse, error) {
	if req.Title == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}
	if req.Content == "" {
		return nil, status.Error(codes.InvalidArgument, "content is required")
	}
	if req.AuthorId == "" {
		return nil, status.Error(codes.InvalidArgument, "author ID is required")
	}

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid author ID format")
	}

	postID := uuid.New()
	now := time.Now()
	slug := generateSlug(req.Title)

	postStatus := req.Status
	if postStatus == "" {
		postStatus = "draft"
	}

	var publishedAt *time.Time
	if postStatus == "published" {
		publishedAt = &now
	}

	tags := ""
	if len(req.Tags) > 0 {
		tags = joinTags(req.Tags)
	}

	post := map[string]interface{}{
		"id":             postID,
		"title":          req.Title,
		"slug":           slug,
		"content":        req.Content,
		"excerpt":        req.Excerpt,
		"status":         postStatus,
		"published_at":   publishedAt,
		"author_id":      authorID,
		"tags":           tags,
		"view_count":     0,
		"featured_image": req.FeaturedImage,
		"created_at":     now,
		"updated_at":     now,
	}

	if err := s.db.Table("posts").Create(post).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to create post")
	}

	return s.GetPost(ctx, &GetPostRequest{Id: postID.String()})
}

// UpdatePost updates an existing post
func (s *GRPCServiceImpl) UpdatePost(ctx context.Context, req *UpdatePostRequest) (*PostResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "post ID is required")
	}

	postID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid post ID format")
	}

	// Check if post exists
	var count int64
	s.db.Table("posts").Where("id = ? AND deleted_at IS NULL", postID).Count(&count)
	if count == 0 {
		return nil, status.Error(codes.NotFound, "post not found")
	}

	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if req.Title != nil {
		updates["title"] = *req.Title
		updates["slug"] = generateSlug(*req.Title)
	}
	if req.Content != nil {
		updates["content"] = *req.Content
	}
	if req.Excerpt != nil {
		updates["excerpt"] = *req.Excerpt
	}
	if req.Status != nil {
		updates["status"] = *req.Status
		if *req.Status == "published" {
			updates["published_at"] = time.Now()
		}
	}
	if len(req.Tags) > 0 {
		updates["tags"] = joinTags(req.Tags)
	}
	if req.FeaturedImage != nil {
		updates["featured_image"] = *req.FeaturedImage
	}

	if err := s.db.Table("posts").Where("id = ?", postID).Updates(updates).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to update post")
	}

	return s.GetPost(ctx, &GetPostRequest{Id: req.Id})
}

// DeletePost deletes a post
func (s *GRPCServiceImpl) DeletePost(ctx context.Context, req *DeletePostRequest) (*DeletePostResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "post ID is required")
	}

	postID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid post ID format")
	}

	result := s.db.Table("posts").Where("id = ?", postID).Update("deleted_at", time.Now())
	if result.Error != nil {
		return nil, status.Error(codes.Internal, "failed to delete post")
	}

	if result.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "post not found")
	}

	return &DeletePostResponse{
		Success: true,
		Message: "Post deleted successfully",
	}, nil
}

// StreamPosts streams posts (server-side streaming)
func (s *GRPCServiceImpl) StreamPosts(req *StreamPostsRequest, stream PostService_StreamPostsServer) error {
	limit := req.Limit
	if limit < 1 || limit > 1000 {
		limit = 100
	}

	query := s.db.Table("posts").Where("deleted_at IS NULL")

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	var posts []struct {
		ID            uuid.UUID `gorm:"type:uuid"`
		Title         string
		Slug          string
		Content       string
		Excerpt       string
		Status        string
		PublishedAt   *time.Time
		AuthorID      uuid.UUID
		Tags          string
		ViewCount     int
		FeaturedImage string
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}

	if err := query.Limit(int(limit)).Order("created_at DESC").Find(&posts).Error; err != nil {
		return status.Error(codes.Internal, "failed to fetch posts")
	}

	for _, post := range posts {
		// Get author info
		var author struct {
			ID        uuid.UUID
			Email     string
			FirstName string
			LastName  string
			AvatarURL string
		}
		s.db.Table("users").Where("id = ?", post.AuthorID).First(&author)

		tags := []string{}
		if post.Tags != "" {
			tags = splitTags(post.Tags)
		}

		publishedAt := ""
		if post.PublishedAt != nil {
			publishedAt = post.PublishedAt.Format(time.RFC3339)
		}

		postResp := &PostResponse{
			Id:            post.ID.String(),
			Title:         post.Title,
			Slug:          post.Slug,
			Content:       post.Content,
			Excerpt:       post.Excerpt,
			Status:        post.Status,
			PublishedAt:   publishedAt,
			Author: &AuthorInfo{
				Id:        author.ID.String(),
				Email:     author.Email,
				FirstName: author.FirstName,
				LastName:  author.LastName,
				AvatarUrl: author.AvatarURL,
			},
			Tags:          tags,
			ViewCount:     int32(post.ViewCount),
			FeaturedImage: post.FeaturedImage,
			CreatedAt:     timestamppb.New(post.CreatedAt),
			UpdatedAt:     timestamppb.New(post.UpdatedAt),
		}

		if err := stream.Send(postResp); err != nil {
			return status.Error(codes.Internal, "failed to stream post")
		}

		// Optional: Add small delay for demonstration
		time.Sleep(10 * time.Millisecond)
	}

	return nil
}

// ============================================================================
// Helper Functions
// ============================================================================

func splitTags(tagsStr string) []string {
	if tagsStr == "" {
		return []string{}
	}
	tags := []string{}
	for _, tag := range strings.Split(tagsStr, ",") {
		if trimmed := strings.TrimSpace(tag); trimmed != "" {
			tags = append(tags, trimmed)
		}
	}
	return tags
}

func joinTags(tags []string) string {
	return strings.Join(tags, ",")
}

func generateSlug(title string) string {
	// Simple slug generation (in production, use a proper slug library)
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove special characters (basic implementation)
	slug = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return -1
	}, slug)
	return fmt.Sprintf("%s-%s", slug, uuid.New().String()[:8])
}