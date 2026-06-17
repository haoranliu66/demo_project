package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

const corsAllowedOriginsEnv = "CORS_ALLOWED_ORIGINS"

var (
	defaultCORSAllowedOrigins = []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
	}
	corsAllowedMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsAllowedHeaders = []string{
		"Authorization",
		"Content-Type",
		"X-Trace-ID",
		"X-User-Geo",
		"X-Geo-Code",
		"X-Device-ID",
	}
	corsExposedHeaders = []string{"X-Trace-ID"}
)

func CORSFromEnv() gin.HandlerFunc {
	return CORS(parseAllowedOrigins(os.Getenv(corsAllowedOriginsEnv)))
}

func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		if normalized := strings.TrimSpace(origin); normalized != "" {
			allowed[normalized] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, ok := allowed[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", strings.Join(corsAllowedMethods, ", "))
			c.Header("Access-Control-Allow-Headers", strings.Join(corsAllowedHeaders, ", "))
			c.Header("Access-Control-Expose-Headers", strings.Join(corsExposedHeaders, ", "))
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func parseAllowedOrigins(value string) []string {
	if strings.TrimSpace(value) == "" {
		return defaultCORSAllowedOrigins
	}

	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}
