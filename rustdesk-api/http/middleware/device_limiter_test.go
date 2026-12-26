package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDeviceRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newIPTokenLimiter(1, 2) // burst 2, refill 1/s

	r := gin.New()
	r.Use(func(c *gin.Context) {
		if !limiter.allow(c.ClientIP()) {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			return
		}
		c.Next()
	})
	r.POST("/heartbeat", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/heartbeat", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, w.Code)
		}
	}

	// 3rd request from same IP should be throttled
	req3 := httptest.NewRequest(http.MethodPost, "/heartbeat", nil)
	req3.RemoteAddr = "10.0.0.1:1234"
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", w3.Code)
	}
	if w3.Header().Get("Retry-After") != "1" {
		t.Fatalf("expected Retry-After=1, got %q", w3.Header().Get("Retry-After"))
	}

	// Different IP should still be allowed
	reqOther := httptest.NewRequest(http.MethodPost, "/heartbeat", nil)
	reqOther.RemoteAddr = "10.0.0.2:1234"
	wOther := httptest.NewRecorder()
	r.ServeHTTP(wOther, reqOther)
	if wOther.Code != http.StatusOK {
		t.Fatalf("other IP expected 200, got %d", wOther.Code)
	}
}
