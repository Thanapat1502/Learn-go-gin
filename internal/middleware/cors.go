package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ทำ middleware พื้นฐาน กรอง source
func CORS(allowedOrigin string) gin.HandlerFunc{
	return func(c *gin.Context){
		c.Writer.Header().Set("Access-Control-Allow_Origin", allowedOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		
		if c.Request.Method == http.MethodOptions{
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	}
}