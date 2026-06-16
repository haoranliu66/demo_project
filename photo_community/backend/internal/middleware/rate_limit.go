package middleware

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(client *redis.Client, limit int, window time.Duration, keyFunc func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if client == nil || limit <= 0 || window <= 0 || keyFunc == nil {
			c.Next()
			return
		}
		key := keyFunc(c)
		if key == "" {
			c.Next()
			return
		}
		ctx := c.Request.Context()
		count, err := client.Incr(ctx, key).Result()
		if err != nil {
			log.Printf("redis rate limit unavailable key=%s: %v", key, err)
			c.Next()
			return
		}
		if count == 1 {
			if err := client.Expire(ctx, key, window).Err(); err != nil {
				log.Printf("redis rate limit expire failed key=%s: %v", key, err)
			}
		}
		if count > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":     42900,
				"msg":      "请求过于频繁，请稍后再试",
				"data":     nil,
				"trace_id": GetTraceID(c),
			})
			return
		}
		c.Next()
	}
}

func IPRateLimitKey(prefix string) func(*gin.Context) string {
	return func(c *gin.Context) string {
		return prefix + c.ClientIP()
	}
}

func UserOrIPRateLimitKey(prefix string) func(*gin.Context) string {
	return func(c *gin.Context) string {
		if userID, ok := GetUserID(c); ok {
			return prefix + strconv.FormatInt(userID, 10)
		}
		return "rate:ip:" + c.ClientIP()
	}
}
