package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimiter_ExceedsBurstReturns429(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// กำหนด rate ต่ำๆ เพื่อไม่ให้ token เติมทันระหว่างลูป และตั้ง burst = 2
	rl := NewIPRateLimiter(1, 2)

	router := gin.New()
	router.Use(RateLimiter(rl))
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	var codes []int
	for i := 0; i < 4; i++ {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = "192.0.2.10:12345" // กำหนด IP ให้ชัดเจน
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}

	// 2 ครั้งแรกควรผ่าน (200), ครั้งที่ 3-4 เกิน burst ควรโดน 429
	if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
		t.Fatalf("expected first 2 requests to be 200, got %v", codes[:2])
	}
	if codes[2] != http.StatusTooManyRequests || codes[3] != http.StatusTooManyRequests {
		t.Fatalf("expected subsequent requests to be 429, got %v", codes[2:])
	}
}