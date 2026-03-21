package routes

import (
	"github.com/amirrajj-dev/go-notes-crud/internal/handlers"
	"github.com/amirrajj-dev/go-notes-crud/internal/middlewares"
	"github.com/amirrajj-dev/go-notes-crud/internal/repository"
	"github.com/amirrajj-dev/go-notes-crud/internal/services"
	"github.com/gin-gonic/gin"
)


func RegisterAuthRoutes(r *gin.Engine) {
	authRepo := repository.NewAuthRepository()
	authService := services.NewAuthService(authRepo)
	handler := handlers.NewUserHandler(authService)
	authGroup := r.Group("/api/auth") 
	{
		authGroup.POST("/register" , handler.Register)
		authGroup.POST("/login" , handler.Login)
		authGroup.GET("/me" , middlewares.AuthMiddleware() , handler.GetMe)
	}
	
}