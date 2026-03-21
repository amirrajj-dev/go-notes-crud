package helpers

import (
	"net/http"

	"github.com/amirrajj-dev/go-notes-crud/internal/utils"
	"github.com/gin-gonic/gin"
)

func BindJSON(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid Request Payload : "+err.Error(), c.Request.URL.Path))
		c.Abort()
		return  false
	}
	return true
}
