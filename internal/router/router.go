package router

import (
	"gin-learn/internal/article"
	"gin-learn/internal/health"
	"gin-learn/internal/item"
	"gin-learn/internal/middleware"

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
	r.Use(middleware.RequestID())

	root := r.Group("/api") // สร้าง root group (/api, /v1, etc.)
	
	health.RegisterRoutes(root, h.Health)
	article.RegisterRoutes(root, h.Article) //ส่ง root router เข้าไปผูกใน handler ของตัวเอง
	item.RegisterRoute(root, h.Item)
	
	// ดูไฟล์ article/handler.go

return r
}