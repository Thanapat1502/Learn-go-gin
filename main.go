package main

import (
	"gin-learn/internal/article"
	"gin-learn/internal/database"
	"gin-learn/internal/health"
	"gin-learn/internal/item"
	"gin-learn/internal/router"
	"log"
)

func main(){

	// เปิด db
	db, err := database.ConnectSQLite("app.db")
	if err != nil{
		log.Fatal(err)
	}

	defer func(){
		if err := db.Close(); err != nil{
			log.Printf("close db error: %v", err)
		}
	}()
	
	// Auto Migrate สร้างตารางจาก struct ได้เลย
	if err := db.AutoMigrate(&item.Item{}, &article.Article{}); err != nil{
		log.Printf("auto migrate failed: %v", err)
	}

	log.Println("Connected to SQLite successfully.")
	
	

	//--------------------------------
	// เตรียม route
	//มีเร้าใหม่ๆ ก็เอามาประกาศตรงนี้
	healthHandler := health.NewHandler(db.DB)
	articleHandler := article.NewHandler(db.DB)
	itemHandler := item.NewHandler(db.DB) 

	// r ถือเป็นตัวหลักในการเรียกเร้าเตอร์ user จะเข้ามาตรงนี้
	// router.New คือฟังก์ชั่นที่เราเขียนเพื่อสร้างเราท์เตอร์ใหม่
	r := router.New(router.Handlers{
		Health: healthHandler,
		Article: articleHandler,
		Item: itemHandler,
	})

	// เปิดเซิร์ฟเวอร์ โดยให้ดัก error ไว้ระหว่างเปิด r.run
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}

	// ขั้นต่อไปดูที่ไฟล์ router.go
}