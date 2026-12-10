package item

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	db *gorm.DB // เปลี่ยนจาก initial items ใน Hnadler เป็น db แทน เพื่อให้เข้าถึงดาต้าเบสได้
}

func NewHandler(db *gorm.DB) *Handler { //รับพารามิเตอร์ gorm.DB เพื่อให้ handler ตัวอื่นเข้าถึง h.db ได้
	return &Handler{db: db}
}

func RegisterRoute(rg *gin.RouterGroup, h *Handler){
	items := rg.Group("/items")
	{
		items.GET("", h.GetAll)
		items.GET("/:id", h.GetByID)
		items.POST("", h.Create)
		items.PATCH("/:id", h.Patch)
		items.DELETE("/:id", h.Delete)
	}
}

func (h *Handler) GetAll(c *gin.Context){
	// c.JSON(http.StatusOK, h.items)
	items := make([]Item, 0) // สร้างสไลด์เปล่า make[] ขึ้นมารับข้อมูล ถ้าไม่มีข้อมูลก็จะส่ง [] ออกไปแทน null
	requestContext := c.Request.Context() //เข้าถึง request body 
	
	// h.db.WithContext(requestContext) เป็น method ของ gorm สำหรับส่ง request context ไปพร้อมกับ query
	// h.db.WithCOntext() จะช่วย cancle คิวรี่ให้ กรณีที่เน็ตหลุดหรือ user ปิดเว็บ  
	if err := h.db.WithContext(requestContext).Order("id asc").Find(&items).Error; err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch items"})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetByID(c *gin.Context){
	// รับค่าไอดีจากสตริงคิวรี่ก่อน 
	id, err := strconv.Atoi(c.Param("id")) 
	if err != nil || id <= 0{
		c.JSON(http.StatusBadRequest, gin.H{"errpr": "id must be number."})
		return
	}

	// สร้าง struct Item เอาไว้โยนให้ db ว่า เรากำลังหาอะไร
	var item Item
	// db.WitchContext(cxt) คือให้ Gorm คุยกับ db 
	// .First(&item, id) คือ เรากำลังหาเรคอร์ด item | Item และหาโดย id 
	if err := h.db.WithContext(c.Request.Context()).First(&item, id).Error; err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return 
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
	return
	}
	
	//คืน 200 และไอเทมที่หาเจอ
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context){
	var req createItemRequest //สร้างตัวรับ request body
	if err := c.ShouldBindJSON(&req); err != nil{ // Validate, convert รีเควสเป็น struct ในฟังก์ชั่นเดียว ไม่ต้องทำ model
		c.JSON(http.StatusBadRequest, gin.H{"error":"Create item failed."})
	}

	// สร้างไอเทมใหม่ โดยเข้าถึงค่า Name, Price, Availible จาก req (Request body) 
	newItem := Item{
		Name: req.Name,
		Price: req.Price,
		Availible: req.Availible,
	}

	// db.WithContext ให้ gorm คุยกับ db แล้วใช้ ORM .Create(&newItem) สร้างเรคอร์ดใหม่ .Error เอาไว้ดัก err
	if err := h.db.WithContext(c.Request.Context()).Create(&newItem).Error; err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"failed to create item"})
		return
	}

	//คืน 200 | newItem เมื่อสร้างเสร็จ
	c.JSON(http.StatusCreated, newItem)
}


func (h *Handler) Patch(c *gin.Context){
	//รับ id จากคิวรี่พาราม
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}

	// กำหนด req body สำหรับ validate body
	var req patchItemRequest

	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// สร้าง item เปล่า เพื่อเอาไปใช้ถาม db
	var item Item
	// เช็คก่อนว่า item id นี้มีจริงไหมก่อนอัพเดต ถ้าไม่มีก็โยน 404 ออกไป
	if err := h.db.WithContext(c.Request.Context()).First(&item, id).Error; err != nil{
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	//สร้าง map เปล่าขึ้นมา เราจะอ่าน req แล้วกำหนดค่าลง map นี้ก่อน ถ้า user ไม่ส่งอะไรมา จะได้ไม่เผลอเขียนทับด้วย 0 | flase | "" ซึ่งเป็นดีฟอล
	// map นี้คือ สร้าง map | [ใช้ string เป็นชื่อคีย์] | และจับคู่กับอะไรก็ได้ any | ข้างในเป็นกล่องเปล่า {}
	updates := map[string]any{} // map เปล่าชื่อ updates
	
	if req.Name != nil {
		updates["name"] = *req.Name //ถ้า req.Name ไม่ใช่ค่าวาง ให้สร้าง คีย์ ["name"] มีค่าเท่ากับ *req.Name 
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}
	if req.Availible != nil {
		updates["availible"] = *req.Availible
	}

	if len(updates) > 0 {
		// db.WithContext(ctx).Model(&item) บอก gorm ก่อนว่า กำลังจะทำอะไรกับตารางไหน และบอกให้มันเช็คเงื่อนไขเบื้องต้น id, etc... (สร้าง WHERE ในคิวรี่ให้)
		// เนื่องจากค่า updates ของเราไม่ได้ตรงกับใน db เป๊ะๆ เลยต้องบอก gorm ก่อนว่า เรากำลังจะทำอะไรที่ไหน
		// .Update(updates) ส่ง map ที่จะอัพไป db ถ้าค่าไหนไม่มีก็ว่างไป db ก็จะไม่ยุ่งกับข้อมูลเก่า 
		if err := h.db.WithContext(c.Request.Context()).Model(&item).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update item"})
			return
		}
	}

	c.JSON(http.StatusOK, item)

}

func (h *Handler) Delete(c *gin.Context){
	//รับ id จากคิวรี่พาราม
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	// Delete 
	res := h.db.WithContext(c.Request.Context()).Delete(&Item{}, id)
	if res.Error != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete item"})
		return
	}

	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error":"item not found"})
		return
	}

	c.Status(http.StatusNoContent)
}