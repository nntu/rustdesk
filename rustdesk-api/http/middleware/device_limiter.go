package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type tokenBucket struct {
	tokens float64
	last   time.Time
}

type ipTokenLimiter struct {
	rate      float64
	burst     float64
	mu        sync.Mutex
	buckets   map[string]*tokenBucket
	lastPrune time.Time
}

const deviceBucketIdle = 10 * time.Minute

func newIPTokenLimiter(rate, burst float64) *ipTokenLimiter {
	return &ipTokenLimiter{
		rate:      rate,
		burst:     burst,
		buckets:   make(map[string]*tokenBucket),
		lastPrune: time.Now(),
	}
}

func (l *ipTokenLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if now.Sub(l.lastPrune) > time.Minute {
		for k, b := range l.buckets {
			if now.Sub(b.last) > deviceBucketIdle {
				delete(l.buckets, k)
			}
		}
		l.lastPrune = now
	}

	b := l.buckets[key]
	if b == nil {
		b = &tokenBucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if el := now.Sub(b.last).Seconds(); el > 0 {
		b.tokens += el * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Default: 50 req/s per IP with burst 300 (safe for corporate NATs with many devices).
var defaultDeviceLimiter = newIPTokenLimiter(50, 300)

// DeviceRateLimit protects unauthenticated device endpoints (/heartbeat, /sysinfo, /audit/*)
// from floods while remaining generous enough for NAT-shared clients.
func DeviceRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !defaultDeviceLimiter.allow(c.ClientIP()) {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			return
		}
		c.Next()
	}
}
