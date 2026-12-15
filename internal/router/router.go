package router

import (
	"gin-learn/internal/article"
	"gin-learn/internal/health"
	"gin-learn/internal/item"
	"gin-learn/internal/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Health *health.Handler
	Article *article.Handler
	Item *item.Handler
}

func New(h Handlers) *gin.Engine {
	r := gin.Default() //สร้าง gin engin 
	// Need RequestID -> Recovery (มีแล้ว) -> Logger (มีแล้ว) -> CORS -> Timeout / RateLim -> Auth
	rl := middleware.NewIPRateLimiter(5,10)
	r.Use(middleware.RequestID(),middleware.Timeout(2*time.Minute), middleware.RateLimiter(rl))

	root := r.Group("/api") // สร้าง root group (/api, /v1, etc.)
	
	health.RegisterRoutes(root, h.Health)
	article.RegisterRoutes(root, h.Article) //ส่ง root router เข้าไปผูกใน handler ของตัวเอง
	item.RegisterRoute(root, h.Item)
	
	// ดูไฟล์ article/handler.go

return r
}