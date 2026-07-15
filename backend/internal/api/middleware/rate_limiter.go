package middleware

import (
	"net/http"
	"sync"
	"time"

	"backend/internal/dto"

	"github.com/gin-gonic/gin"
)

type ipLimiter struct {
	requests []time.Time
}

var (
	limitMutex sync.Mutex
	ipMap      = make(map[string]*ipLimiter)
)

// RateLimiter creates a middleware that limits requests per IP
// limit: max requests allowed in the window
// window: duration of the rate limit window
func RateLimiter(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		limitMutex.Lock()
		limiter, exists := ipMap[ip]
		if !exists {
			limiter = &ipLimiter{requests: []time.Time{}}
			ipMap[ip] = limiter
		}

		now := time.Now()
		// Clean up old requests outside the window
		cutoff := now.Add(-window)
		var activeRequests []time.Time
		for _, t := range limiter.requests {
			if t.After(cutoff) {
				activeRequests = append(activeRequests, t)
			}
		}
		limiter.requests = activeRequests

		if len(limiter.requests) >= limit {
			limitMutex.Unlock()
			c.JSON(http.StatusTooManyRequests, dto.APIResponse{
				Success: false,
				Message: "Too many requests. Please slow down and try again later.",
			})
			c.Abort()
			return
		}

		limiter.requests = append(limiter.requests, now)
		limitMutex.Unlock()

		c.Next()
	}
}
