package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIDKey = "request_id"
const RequestIDHeader = "X-Request-ID"

//middlewear พื้นฐาน สร้าง request id แล้วแปะไปกับ header + ส่งกลับให้ client ด้วย
func RequestID() gin.HandlerFunc{
	//รีเทิร์นฟังก์ชั่นออกไป โดยเป็นฟังก์ชั่นที่รับ gin.context เหมือน handler 
	return func(c *gin.Context){
		// c.GetHeader คือเอาไว้อ่านค่าจาก header | อันนี้คือขออ่าน X-Request-ID
		reqID := c.GetHeader(RequestIDHeader)
		// กรณีที่ไม่มี X-Request-ID ให้เจนใหม่
		if reqID == ""{
			reqID = uuid.NewString()
		}

		// c.Set เก็บไว้ใน context ให้ Handler / Logger เอาไปใช้ต่อ 
		c.Set(RequestIDKey, reqID)

		// แนบกลับไป Response Header ให้ Client เห็นด้วย
		c.Writer.Header().Set(RequestIDHeader, reqID)
		c.Writer.Header().Set("X-Test-Status", "MW Up: Add request id")

		//สั่งให้ Go ทำงานต่อไปยัง mw ตัวอื่น
		c.Next()
	}
}