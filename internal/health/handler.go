package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler{
	return &Handler{db:db}
}

func RegisterRoutes(routerGroup *gin.RouterGroup, h *Handler) {
	//ฟังก์ชั่นมัดรวม router ภายใต้ group 
	// รับ root router (/api) จากไฟล์ชั้น router -> ดูไฟล์ router
	health := routerGroup.Group("/health")
	{
		health.GET("", h.Check)
		}
}

func (h *Handler) Check(c *gin.Context){
	ctx, cancle := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancle()

	sqlDB, err := h.db.DB()
	if err != nil{
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":"error",
			"db":"unavailable",
			"error": err.Error(),
		})
		return
	}

	if err := sqlDB.PingContext(ctx); err != nil{
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"db":"down",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status" : "OK",
		"db" : "up",
	})
}