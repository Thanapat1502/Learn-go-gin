package old_assest

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
)

func old_assest(){

	// Simple CRUD for reference

	type Item struct {
		ID int `json:"id"`
		Name string `json:"name"`
		Done bool `json:"done"`
	}

	type Article struct{
		ID int `json:"id"`
		Title string `json:"title" binding:"required,min=2"`
		Auther string `json:"auther"`
		Body string `json:"body" binding:"required,min=2"`
		Published bool `json:"published"`
	}

	articles := []Article{
		{ID: 1, Title: "Gundum vol.1", Auther: "Bandai", Body: "lorem", Published: true},
		{ID: 2, Title: "Gundum vol.2", Auther: "Bandai", Body: "lorem", Published: true},
		{ID: 3, Title: "Gundum vol.3", Auther: "Bandai", Body: "lorem", Published: true},
	}
	currentID := 4

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	// gin.Context คือหน่วยเก็บข้อมูลชั่วคราวของ req | method สำหรับตอบกลับ res
	r.GET("/ping", func(c *gin.Context){ //เมื่อมี GET วิ่งเข้า /ping จะส่ง req เข้าสู่ฟังก์ชั่นใน agument 2 
		// Get อย่างง่าย
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{ // ส่ง status 200 | gin.H ใช้สร้าง JSON ตอบกลับ | ใช้ struct แทนได้ถ้าข้อมูลใหญ่
			"message" : "pong",
		})
	})

	// Route GET สำหรับแกะพารามออกมาจาก request
	r.GET("/items/:id", func(c *gin.Context){
		idParam := c.Param("id") // ดักพาราม :id | ได้เป็น string เสมอ
		id, err := strconv.Atoi(idParam) // strconv.Atoi() เอาไว้แปลง string เป็น int
		
		if err != nil {
			// สมมติแปลงไม่ได้ พารามไม่ใช่ int
			c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a number"}) 
			return
		}

		detail := c.DefaultQuery("detail", "false") // ดึงค่าจาก query เช่น /item/10?detail=true

		c.JSON(http.StatusOK, gin.H{
			"id": id,
			"detail": detail,
		})
	})

	// Route POST 
	r.POST("/item", func(c *gin.Context){
		// กำหนดก่อนว่า req ควรจะมี Name ยาว 2 ตัวอักษร binding:"required,min=2"
		var req struct {
			Name string `json:"name" binding:"required,min=2"`
		}

		if err := c.ShouldBindJSON(&req); err != nil{ // validate ว่า binding มาแล้วใช่ไหม
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// สร้าง item ขึ้นมา ตัวอย่างนี้แค่สร้างแล้วส่งกลับเฉยๆ
		createdItem := Item{
			ID: 1,
			Name: req.Name, 
			Done: false,
		}

		c.JSON(http.StatusCreated, createdItem)
	})

	//-----------------------------------------------
	// create crud for article about Gundum
	// GET Gundum article | all
	r.GET("/gundums", func(c *gin.Context){
		c.JSON(http.StatusOK, articles)
	})
	// GET Gundum article | by id
	r.GET("/gundums/:id", func(c *gin.Context){
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error" : "id must be number."})
			return
		}

		for _, article := range articles{
			if article.ID == id{
				c.JSON(http.StatusOK, article)
			return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{"error":"Article not found."})

	})
	// POST Gundum article
	r.POST("/gundums", func(c *gin.Context){
		// ใน gin เราจะดึง body ออกมายัดใส่ struct ให้เลย ไม่ต้องแกะเองแบบ JS
		type CreateArticle struct{
			Title string `json:"title" binding:"required,min=2"` //จะแกะ body JSON ที่เป็น title ใส่ช่องนี้ให้เลย
			Auther string `json:"auther"`
			Body string `json:"body" binding:"required,min=2"`
			Published bool `json:"published"`
		}

		var req CreateArticle // สร้าง req ออกมารับค่าจาก request body
		if err := c.ShouldBindJSON(&req); err != nil{ // Validate binding ตรวจกฎ binding + แปลงค่าเป็น req ให้ใช้ได้เลย
			c.JSON(http.StatusBadRequest, gin.H{"error":"Create article failed"})
			return
		}
		createdArticle := Article{
			ID: currentID,
			Title: req.Title, // ใส่ค่าใน Article ใหม่เหมือน JS โดยใช้ค่าจาก req.Title, req.Body, ...
			Auther: req.Auther,
			Body: req.Body,
			Published: req.Published,
		}
		c.JSON(http.StatusCreated, createdArticle)
		currentID++ // สมมติการเปลี่ยนไอดี ของจริงต้องต่อกับ DB
	})
	// PATCH Gundum article | by id
	r.PATCH("/gundums/:id", func(c *gin.Context){
		type PatchArticleRequest struct {
			Title     *string `json:"title" binding:"omitempty,min=2"`
			Auther    *string `json:"auther" binding:"omitempty,min=2"`
			Body      *string `json:"body" binding:"omitempty,min=2"`
			Published *bool   `json:"published"`
		}
		

		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil{
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var req PatchArticleRequest
		if err := c.ShouldBindBodyWithJSON(&req); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
		}

		for i := range articles{
			if articles[i].ID == id {
				if req.Title != nil{
					articles[i].Title = *req.Title
				}
				if req.Auther != nil {
					articles[i].Auther = *req.Auther
				}
				if req.Body != nil {
					articles[i].Body = *req.Body
				}
				if req.Published != nil {
					articles[i].Published = *req.Published
				}
				c.JSON(http.StatusOK, articles[i])
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{"error":"article not found"})

	})
	// DEL Gundum article | by id

	r.DELETE("/gundums/:id", func(c *gin.Context){
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for i, art := range articles{
		if art.ID == id{
			articles = slices.Delete(articles, i, i+1)
			c.Status(http.StatusNoContent)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
	})

	// Start server on port 8080 (default)
	// Server will Listen on 0.0.0.0:8080 (localhost:8080)
	r.Run()
	fmt.Println("Server running.")
}