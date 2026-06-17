package server

import (
	"time"

	"photo-community-backend/internal/handler"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type routerOptions struct {
	authHandler     *handler.AuthHandler
	postHandler     *handler.PostHandler
	trackingHandler *handler.TrackingHandler
	redisClient     *redis.Client
	jwtSecret       string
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

func WithTracking(trackingHandler *handler.TrackingHandler, jwtSecret string) Option {
	return func(options *routerOptions) {
		options.trackingHandler = trackingHandler
		options.jwtSecret = jwtSecret
	}
}

func WithRedis(redisClient *redis.Client) Option {
	return func(options *routerOptions) {
		options.redisClient = redisClient
	}
}

func NewRouter(options ...Option) *gin.Engine {
	configured := &routerOptions{}
	for _, option := range options {
		option(configured)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.TraceID(), middleware.CORSFromEnv())

	router.GET("/healthz", func(c *gin.Context) {
		response.JSON(c, 200, 20000, "ok", gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	v1.GET("/ping", func(c *gin.Context) {
		response.JSON(c, 200, 20000, "ok", gin.H{"message": "pong"})
	})

	if configured.authHandler != nil && configured.jwtSecret != "" {
		auth := v1.Group("/auth")
		auth.POST("/register", configured.authHandler.Register)
		auth.POST(
			"/login",
			middleware.RateLimit(configured.redisClient, 20, time.Minute, middleware.IPRateLimitKey("rate:ip:")),
			configured.authHandler.Login,
		)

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
			protectedPosts.GET(
				"/:post_id",
				middleware.RateLimit(configured.redisClient, 120, time.Minute, middleware.UserOrIPRateLimitKey("rate:user:")),
				configured.postHandler.Get,
			)
		}
	}

	if configured.trackingHandler != nil && configured.jwtSecret != "" {
		tracking := v1.Group("/tracking", middleware.JWTAuth(configured.jwtSecret))
		tracking.POST(
			"/events",
			middleware.RateLimit(configured.redisClient, 60, time.Minute, middleware.UserOrIPRateLimitKey("rate:user:")),
			configured.trackingHandler.PublishEvents,
		)
	}

	return router
}
