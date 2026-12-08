package router

import (
	"gin-learn/internal/article"
	"gin-learn/internal/item"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Article *article.Handler
	Item *item.Handler
}

func New(h Handlers) *gin.Engine {
	r := gin.Default() //สร้าง gin engin 

	root := r.Group("/api") // สร้าง root group (/api, /v1, etc.)
	
	article.RegisterRoutes(root, h.Article) //ส่ง root router เข้าไปผูกใน handler ของตัวเอง
	item.RegisterRoute(root, h.Item)
	
	// ดูไฟล์ article/handler.go

return r
}