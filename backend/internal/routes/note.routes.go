package routes

import (
	"github.com/amirrajj-dev/go-notes-crud/internal/handlers"
	"github.com/amirrajj-dev/go-notes-crud/internal/middlewares"
	"github.com/amirrajj-dev/go-notes-crud/internal/repository"
	"github.com/amirrajj-dev/go-notes-crud/internal/services"
	"github.com/gin-gonic/gin"
)


func RegisterNoteRoutes(r *gin.Engine){
	noteRepo := repository.NewNoteRepository()
	authRepo := repository.NewAuthRepository()
	noteService := services.NewNoteService(noteRepo , authRepo)
	handler := handlers.NewNoteHandler(noteService)

	notesGroup := r.Group("/api/notes")
	notesGroup.Use(middlewares.AuthMiddleware())
	{
		notesGroup.POST("" , handler.Create)
		notesGroup.GET("" , handler.FindAll)
		notesGroup.GET("/:id" , handler.FindOne)
		notesGroup.DELETE("/:id" , handler.Delete)
		notesGroup.PUT("/:id" , handler.Update)
	}
}