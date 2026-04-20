package server

import (
	"net/http"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/middlewares"
	"github.com/amirrajj-dev/go-notes-crud/internal/routes"
	"github.com/gin-gonic/gin"
	_ "github.com/amirrajj-dev/go-notes-crud/docs"
    ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
)


func NewServer() *gin.Engine {
	r := gin.Default()
	r.GET("/api/health" , func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK , gin.H{
			"success" : true,
			"timestamp" : time.Now().UTC().String(),
			"path" : ctx.Request.URL.Path,
			"message" : "OK",
		})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Use(middlewares.CorsMiddleware())
	routes.RegisterNoteRoutes(r)
	routes.RegisterAuthRoutes(r)
	return r
}