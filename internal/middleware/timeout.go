package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Timeout(d time.Duration) gin.HandlerFunc{
	//เช็คคำขอที่่ถูฏเปิดค้างไว้ 
	return func(c *gin.Context){
		// สร้าง context แบบมี timeout 
		ctx, cancle := context.WithTimeout(c.Request.Context(), d)
		defer cancle()

		//แทนที่ context ใน *http.Request ด้วยตัวที่มี timeout 
		c.Request = c.Request.WithContext(ctx)

		// middleware จะทำงานส่วนที่อยู่เหนือ next ระหว่าง request วิ่งเข้า
		c.Next()
		// และทำงานโค้ดใต้ next อีกครั้ง หลังคำขอวิ่งเข้า header ไปแล้ว 
		// เอาไว้ใช้จับเวลา req ได้ว่า กว่าจะทำเสร็จใช้เวลานานแค่ไหน

		// ถ้า หมดเวลา และ ยังไม่ได้เขียน respond ให้เขียน 502 timeout ไปด้วย
		// c.Writer.Written() หมายถึง เขียนคำตอบไปแล้วหรือไม่ ปกติมีค่าเป็น bool
		if ctx.Err() == context.DeadlineExceeded && !c.Writer.Written() {
			c.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{
				"error":"request timeout",
			})
		}
	}
}