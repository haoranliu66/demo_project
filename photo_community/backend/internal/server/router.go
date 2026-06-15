package server

import (
	"photo-community-backend/internal/handler"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"

	"github.com/gin-gonic/gin"
)

type routerOptions struct {
	authHandler *handler.AuthHandler
	jwtSecret   string
}

type Option func(*routerOptions)

func WithAuth(authHandler *handler.AuthHandler, jwtSecret string) Option {
	return func(options *routerOptions) {
		options.authHandler = authHandler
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

	return router
}
