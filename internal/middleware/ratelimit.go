package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type ipLimiter struct {
	limiter *rate.Limiter
	lastSeen time.Time
}
 type IPRateLimiter struct {
	mu sync.Mutex
	limiters map[string]*ipLimiter
	r rate.Limit
	burst int
 }

 func NewIPRateLimiter(r rate.Limit, burst int) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*ipLimiter),
		r: r,
		burst: burst,
	}
 }

 func (rl *IPRateLimiter) getLimiter(ip string) *rate.Limiter{
	rl.mu.Lock()
	defer rl.mu.Unlock()

	entry, exists := rl.limiters[ip]
	if !exists{
		limiter := rate.NewLimiter(rl.r, rl.burst)
		rl.limiters[ip] = &ipLimiter{
			limiter: limiter,
			lastSeen: time.Now(),
		}
		return limiter
	}
	entry.lastSeen = time.Now()
	
	return entry.limiter
 }

 func RateLimiter(rl *IPRateLimiter) gin.HandlerFunc{
	return func(c *gin.Context){
		ip := c.ClientIP()
		if !rl.getLimiter(ip).Allow(){
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":"too many requests",
			})
			return
		}
		c.Next()
	}

 }
