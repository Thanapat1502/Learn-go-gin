package article

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { //ฟังก์ชั่นสร้างข้อมูลตั้งต้นของ Handler ในที่นี้ คือสร้าง article ตั้งต้นไว้ให้
	return &Handler{db: db}
}

func RegisterRoutes(routerGroup *gin.RouterGroup, h *Handler) {
	//ฟังก์ชั่นมัดรวม router ภายใต้ group 
	// รับ root router (/api) จากไฟล์ชั้น router -> ดูไฟล์ router
	gundums := routerGroup.Group("/gundums")
	{
		gundums.GET("", h.GetAll)
		gundums.GET("/:id", h.GetByID)
		gundums.POST("", h.Create)
		gundums.PATCH("/:id", h.Patch)
		gundums.DELETE("/:id", h.Delete)
	}
}

// เมธอด CRUD เอาไปผูกกับ Handler ของ article ไว่เลย เรียกใช้ง่าย
func (h *Handler) GetAll(c *gin.Context) {
	// สร้าง slide เปล่า
	articles := make([]Article,0)

	// ถาม db.WithContext ว่าให้หา &articles หน่อย
	if err := h.db.WithContext(c.Request.Context()).Order("id asc").Find(&articles).Error; err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"failed to fetch articles"})
		return
	}
	// รีเทิร์น 200 และ article
	c.JSON(http.StatusOK, articles)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be number."})
		return
	}

	fmt.Println(id)

	//สร้าง struct เปล่าออกมา สำหรับถาม db ว่าเรากำลังหา Article
	var foundedArticle Article

	//Find(.article, id)
	if err := h.db.WithContext(c.Request.Context()).First(&foundedArticle, id).Error; err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			c.JSON(http.StatusNotFound, gin.H{"error":"item not found"})
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error":"internal server error"})
		return
	}
	
	fmt.Println(foundedArticle)

	//return 200 และอาร์ติเคิลที่หาเจอ
	c.JSON(http.StatusOK,foundedArticle)
}

func (h *Handler) Create(c *gin.Context) {
	var req createArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Create article failed"})
		return
	}

	newArticle := Article{
		Title:     req.Title,
		Auther:    req.Auther,
		Body:      req.Body,
		Published: req.Published,
	}

	if err := h.db.WithContext(c.Request.Context()).Create(&newArticle).Error; err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"failed to create item"})
		return
	}

	c.JSON(http.StatusCreated, newArticle)
}

func (h *Handler) Patch(c *gin.Context) {
	//รับ id
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	//สร้าง req เอาไว้ validate doby
	var req patchArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	//สร้าง var เอาไว้ถาม db
	var founded Article
	if err := h.db.WithContext(c.Request.Context()).First(&founded, id).Error; err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound){
			c.JSON(http.StatusNotFound, gin.H{"error":"article not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	
	//สร้าง map [string]any{}
	updates := map[string]any{}

	if req.Title != nil{
		updates["title"] = *req.Title
	}
	if req.Body != nil{
		updates["body"] = *req.Body
	}
	if req.Auther != nil{
		updates["auther"] = *req.Auther
	}
	if req.Published != nil{
		updates["published"] = *req.Published
	}

	if len(updates) > 0{
		if err := h.db.WithContext(c.Request.Context()).Model(&founded).Updates(updates).Error; err != nil{
			c.JSON(http.StatusInternalServerError, gin.H{"error":"failed to update article"})
			return
		}
	}

	c.JSON(http.StatusOK, founded)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	res := h.db.WithContext(c.Request.Context()).Delete(&Article{}, id)
	if res.Error != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"failed to delete item"})
		return
	}
	if res.RowsAffected == 0{
		c.JSON(http.StatusNotFound, gin.H{"error":"article not found"})
	return
	}
	c.Status(http.StatusNoContent)
}