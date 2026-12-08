package item

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Item struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	Availible bool   `json:"isAvailible"`
}

type createItemRequest struct {
	Name      string `json:"name" binding:"required,min=2"`
	Price     int    `json:"price"`
	Availible bool   `json:"isAvailible"`
}

type patchItemRequest struct {
	Name      *string `json:"name" binding:"required,min=2"`
	Price     *int    `json:"price"`
	Availible *bool   `json:"isAvailible"`
}

type Handler struct {
	items     []Item
	currentID int
}

func NewHandler() *Handler {
	return &Handler{
		items: []Item{
			{ID: 1, Name: "Gunpla 1", Price: 1000, Availible: true},
			{ID: 2, Name: "Unicon", Price: 7000, Availible: true},
			{ID: 3, Name: "Double O", Price: 9000, Availible: true},
		},
		currentID: 4,
	}
}

func RegisterRoute(rg *gin.RouterGroup, h *Handler){
	items := rg.Group("/items")
	{
		items.GET("", h.List)
		items.GET("/:id", h.GetByID)
		items.POST("", h.Create)
		items.PATCH("/:id", h.Patch)
		items.DELETE("/:id", h.Delete)
	}
}

func (h *Handler) List(c *gin.Context){
	c.JSON(http.StatusOK, h.items)
}

func (h *Handler) GetByID(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"errpr": "id must be number."})
		return
	}

	for _, item := range h.items{
		if item.ID == id {
			c.JSON(http.StatusOK, item)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})

}

func (h *Handler) Create(c *gin.Context){
	var req createItemRequest
	if err := c.ShouldBindJSON(&req); err != nil{ // Validate, convert รีเควสเป็น struct ในฟังก์ชั่นเดียว ไม่ต้องทำ model
		c.JSON(http.StatusBadRequest, gin.H{"error":"Create item failed."})
	}

	newItem := Item{
		ID: h.currentID,
		Name: req.Name,
		Price: req.Price,
		Availible: req.Availible,
	}

	h.items = append(h.items, newItem)
	h.currentID++
	c.JSON(http.StatusCreated, newItem)
}


func (h *Handler) Patch(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}

	var req patchItemRequest

	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	for i := range h.items{
		if h.items[i].ID == id{
			if req.Name != nil {
				h.items[i].Name = *req.Name
			}
			if req.Price != nil{
				h.items[i].Price = *req.Price
			}
			if req.Availible != nil{
				h.items[i].Availible = *req.Availible
			}
			c.JSON(http.StatusOK, h.items[i])
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
}

func (h *Handler) Delete(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for i, item := range h.items{
		if item.ID == id{
			h.items = slices.Delete(h.items, i, i+1)
			c.Status(http.StatusNoContent)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error":"article not found."})
}