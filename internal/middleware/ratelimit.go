package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func RateLimiterMiddleware(rps int, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(rps), burst)

	var mu sync.Mutex

	return func(c *gin.Context) {
		mu.Lock()

		if !limiter.Allow() {
			mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":  "Too many requests",
				"code":   http.StatusTooManyRequests,
				"limit":  rps,
				"burst":  burst,
			})
			c.Abort()
			return 
		}
		mu.Unlock()

		c.Next()
	}
}