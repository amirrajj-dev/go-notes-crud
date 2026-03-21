package utils

import "github.com/gin-gonic/gin"


func GetUserIDFromContext(c *gin.Context) (string, bool) {
	userID , exists := c.Get("userID")
	if !exists {
		return "", false
	}
	return userID.(string) , true
}