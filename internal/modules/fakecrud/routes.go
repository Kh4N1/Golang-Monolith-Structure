package fakecrud

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteDependencies holds dependencies needed for crud routes
type RouteDependencies struct {
	DB              *gorm.DB
	AuthMiddleware  gin.HandlerFunc  // Simple function-based middleware
}

// RegisterRoutes registers all post-related routes
func RegisterRoutes(rg *gin.RouterGroup, deps *RouteDependencies) {
	// Initialize services
	store := NewCrudStore(deps.DB)
	service := NewCrudService(store)
	handler := NewCrudHandler(service)

	// Posts group: /api/v1/posts
	postsGroup := rg.Group("/posts")
	{
		// Public endpoints (no authentication required)
		postsGroup.GET("", handler.ListPosts)                        // GET /posts - list all posts
		postsGroup.GET("/search", handler.SearchPosts)               // GET /posts/search?q=query
		postsGroup.GET("/stats", handler.GetPostStats)               // GET /posts/stats
		postsGroup.GET("/recent", handler.GetRecentPosts)            // GET /posts/recent?limit=10
		postsGroup.GET("/popular", handler.GetPopularPosts)          // GET /posts/popular?limit=10
		postsGroup.GET("/:id", handler.GetPost)                      // GET /posts/:id
		postsGroup.GET("/slug/:slug", handler.GetPostBySlug)         // GET /posts/slug/:slug
		postsGroup.GET("/author/:author_id", handler.GetAuthorPosts) // GET /posts/author/:id

		// Protected endpoints (authentication required)
		if deps.AuthMiddleware != nil {
			authenticated := postsGroup.Group("")
			authenticated.Use(deps.AuthMiddleware)
			{
				authenticated.POST("", handler.CreatePost)       // POST /posts - create new post
				authenticated.PUT("/:id", handler.UpdatePost)    // PUT /posts/:id - update post
				authenticated.DELETE("/:id", handler.DeletePost) // DELETE /posts/:id - delete post
			}
		}
	}
}