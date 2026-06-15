package server

import (
	"photo-community-backend/internal/handler"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"

	"github.com/gin-gonic/gin"
)

type routerOptions struct {
	authHandler *handler.AuthHandler
	postHandler *handler.PostHandler
	jwtSecret   string
}

type Option func(*routerOptions)

func WithAuth(authHandler *handler.AuthHandler, jwtSecret string) Option {
	return func(options *routerOptions) {
		options.authHandler = authHandler
		options.jwtSecret = jwtSecret
	}
}

func WithPosts(postHandler *handler.PostHandler, jwtSecret string) Option {
	return func(options *routerOptions) {
		options.postHandler = postHandler
		options.jwtSecret = jwtSecret
	}
}

func NewRouter(options ...Option) *gin.Engine {
	configured := &routerOptions{}
	for _, option := range options {
		option(configured)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.TraceID())

	router.GET("/healthz", func(c *gin.Context) {
		response.Success(c, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	v1.GET("/ping", func(c *gin.Context) {
		response.Success(c, gin.H{"message": "pong"})
	})

	if configured.authHandler != nil && configured.jwtSecret != "" {
		auth := v1.Group("/auth")
		auth.POST("/register", configured.authHandler.Register)
		auth.POST("/login", configured.authHandler.Login)

		users := v1.Group("/users", middleware.JWTAuth(configured.jwtSecret))
		users.GET("/me", configured.authHandler.Me)
	}

	if configured.postHandler != nil {
		posts := v1.Group("/posts")
		posts.GET("/public", configured.postHandler.ListPublic)

		if configured.jwtSecret != "" {
			protectedPosts := posts.Group("", middleware.JWTAuth(configured.jwtSecret))
			protectedPosts.GET("/me", configured.postHandler.ListMine)
			protectedPosts.POST("", configured.postHandler.Create)
			protectedPosts.PUT("/:post_id", configured.postHandler.Update)
			protectedPosts.POST("/:post_id/publish", configured.postHandler.Publish)
			protectedPosts.GET("/:post_id", configured.postHandler.Get)
		}
	}

	return router
}
