package server

import (
	_ "github.com/amirrajj-dev/go-notes-crud/docs"
	"github.com/amirrajj-dev/go-notes-crud/internal/handlers"
	"github.com/amirrajj-dev/go-notes-crud/internal/middlewares"
	"github.com/amirrajj-dev/go-notes-crud/internal/routes"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)


func NewServer() *gin.Engine {
	r := gin.Default()
	healthHandler := handlers.NewHealthHandler()
	r.GET("/api/health", healthHandler.HealthCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Use(middlewares.CorsMiddleware())
	routes.RegisterNoteRoutes(r)
	routes.RegisterAuthRoutes(r)
	return r
}