package middlewares

import (
	"net/http"

	"github.com/amirrajj-dev/go-notes-crud/internal/configs"
	"github.com/amirrajj-dev/go-notes-crud/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c*gin.Context) {
		noteAppToken , err := c.Cookie(configs.Configs.COOKIE_NAME)
		if err != nil {
			c.JSON(http.StatusUnauthorized , utils.NewErrorResponse("not authenticated" , c.Request.URL.Path))
			c.Abort()
			return 
		}
		token , err := jwt.Parse(noteAppToken , func(t *jwt.Token) (any, error) {
			if _ , ok := t.Method.(*jwt.SigningMethodHMAC);!ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(configs.Configs.JWT_SECRET), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("invalid token" , c.Request.URL.Path))
			c.Abort()
			return
		}

		claims , ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("Invalid token claims" , c.Request.URL.Path))
			c.Abort()
			return
		}
		c.Set("userID" , claims["id"])
		c.Set("userEmail" , claims["email"])
		c.Next()
	}
}