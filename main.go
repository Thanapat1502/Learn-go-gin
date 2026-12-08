package main

import (
	"gin-learn/internal/article"
	"gin-learn/internal/item"
	"gin-learn/internal/router"
	"log"
)

func main(){
	// มีหน้าที่แค่เปิดเซิร์ฟเวอร์ เตรียม route ให้ router.New(router.Handlers{...})
	articleHandler := article.NewHandler()
	itemHandler := item.NewHandler() //มีเร้าใหม่ๆ ก็เอามาประกาศตรงนี้
	// r ถือเป็นตัวหลักในการเรียกเร้าเตอร์ user จะเข้ามาตรงนี้
	// router.New คือฟังก์ชั่นที่เราเขียนเพื่อสร้างเราท์เตอร์ใหม่
	r := router.New(router.Handlers{
		Article: articleHandler,
		Item: itemHandler,
	})

	// เปิดเซิร์ฟเวอร์ โดยให้ดัก error ไว้ระหว่างเปิด r.run
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}

	// ขั้นต่อไปดูที่ไฟล์ router.go
}