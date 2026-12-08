package article

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Article struct{
		ID int `json:"id"`
		Title string `json:"title" binding:"required,min=2"`
		Auther string `json:"auther"`
		Body string `json:"body" binding:"required,min=2"`
		Published bool `json:"published"`
	}

type createArticleRequest struct {
	Title     string `json:"title" binding:"required,min=2"`
	Auther    string `json:"auther"`
	Body      string `json:"body" binding:"required,min=2"`
	Published bool   `json:"published"`
}

type patchArticleRequest struct {
	Title     *string `json:"title" binding:"omitempty,min=2"`
	Auther    *string `json:"auther" binding:"omitempty,min=2"`
	Body      *string `json:"body" binding:"omitempty,min=2"`
	Published *bool   `json:"published"`
}

type Handler struct { 
	// พิมพ์เขียวตั้งต้นสำหรับจัดการ้อมูลภายใน article มัดรวมกันไว้เลย
	// แนบ method ด้านล่างไปด้วย
	articles  []Article
	currentID int
}

func NewHandler() *Handler { //ฟังก์ชั่นสร้างข้อมูลตั้งต้นของ Handler ในที่นี้ คือสร้าง article ตั้งต้นไว้ให้
	return &Handler{
		articles: []Article{
			{ID: 1, Title: "Gundum vol.1", Auther: "Bandai", Body: "lorem", Published: true},
			{ID: 2, Title: "Gundum vol.2", Auther: "Bandai", Body: "lorem", Published: true},
			{ID: 3, Title: "Gundum vol.3", Auther: "Bandai", Body: "lorem", Published: true},
		},
		currentID: 4,
	}
}

func RegisterRoutes(routerGroup *gin.RouterGroup, h *Handler) {
	//ฟังก์ชั่นมัดรวม router ภายใต้ group 
	// รับ root router (/api) จากไฟล์ชั้น router -> ดูไฟล์ router
	gundums := routerGroup.Group("/gundums")
	{
		gundums.GET("", h.List)
		gundums.GET("/:id", h.GetByID)
		gundums.POST("", h.Create)
		gundums.PATCH("/:id", h.Patch)
		gundums.DELETE("/:id", h.Delete)
	}
}

// เมธอด CRUD เอาไปผูกกับ Handler ของ article ไว่เลย เรียกใช้ง่าย
func (h *Handler) List(c *gin.Context) {
	c.JSON(http.StatusOK, h.articles)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be number."})
		return
	}

	for _, art := range h.articles {
		if art.ID == id {
			c.JSON(http.StatusOK, art)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Article not found."})
}

func (h *Handler) Create(c *gin.Context) {
	var req createArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Create article failed"})
		return
	}

	created := Article{
		ID:        h.currentID,
		Title:     req.Title,
		Auther:    req.Auther,
		Body:      req.Body,
		Published: req.Published,
	}
	h.articles = append(h.articles, created)
	h.currentID++

	c.JSON(http.StatusCreated, created)
}

func (h *Handler) Patch(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req patchArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	for i := range h.articles {
		if h.articles[i].ID == id {
			if req.Title != nil {
				h.articles[i].Title = *req.Title
			}
			if req.Auther != nil {
				h.articles[i].Auther = *req.Auther
			}
			if req.Body != nil {
				h.articles[i].Body = *req.Body
			}
			if req.Published != nil {
				h.articles[i].Published = *req.Published
			}
			c.JSON(http.StatusOK, h.articles[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for i, art := range h.articles {
		if art.ID == id {
			h.articles = slices.Delete(h.articles, i, i+1)
			c.Status(http.StatusNoContent)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
}