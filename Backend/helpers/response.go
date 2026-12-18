package helpers

import "github.com/gin-gonic/gin"

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message, "is_success": false})
}

func Success(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, gin.H{"message": message, "is_success": true, "data": data})
}
