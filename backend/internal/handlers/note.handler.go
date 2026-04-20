package handlers

import (
	"net/http"

	"github.com/amirrajj-dev/go-notes-crud/internal/helpers"
	"github.com/amirrajj-dev/go-notes-crud/internal/models"
	"github.com/amirrajj-dev/go-notes-crud/internal/services"
	"github.com/amirrajj-dev/go-notes-crud/internal/utils"
	"github.com/gin-gonic/gin"
)

type NoteHandler struct {
	noteService services.NoteService
}

func NewNoteHandler(noteService services.NoteService) *NoteHandler {
	return &NoteHandler{
		noteService: noteService,
	}
}

// Create godoc
// @Summary Create a new note
// @Description Create a note for the authenticated user
// @Tags notes
// @Accept json
// @Produce json
// @Param note body models.CreateNoteRequest true "Note data"
// @Success 201 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse "unauthorized"
// @Failure 500 {object} utils.ErrorResponse "internal error"
// @Security ApiKeyAuth
// @Router /api/notes [post]
func (h *NoteHandler) Create(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("unautorized", c.Request.URL.Path))
		return
	}
	var req models.CreateNoteRequest
	if !helpers.BindJSON(c, &req) {
		return
	}
	note, err := h.noteService.Create(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	c.JSON(http.StatusCreated, utils.NewSuccessResponse("note created successfully", note, c.Request.URL.Path))
}

// FindAll godoc
// @Summary List all notes of the current user
// @Description Returns a paginated list of notes belonging to the authenticated user
// @Tags notes
// @Produce json
// @Success 200 {object} utils.SuccessResponseWithTotal "notes list"
// @Failure 401 {object} utils.ErrorResponse "unauthorized"
// @Failure 500 {object} utils.ErrorResponse "internal error"
// @Security ApiKeyAuth
// @Router /api/notes [get]
func (h *NoteHandler) FindAll(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("unautorized", c.Request.URL.Path))
		return
	}
	notes, total, err := h.noteService.FindAll(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	c.JSON(http.StatusOK, utils.NewSuccessResponseWithTotal("notes fetched succesfully", notes, total, c.Request.URL.Path))
}

// FindOne godoc
// @Summary Get a single note
// @Description Retrieve a note by its ID (must belong to the authenticated user)
// @Tags notes
// @Produce json
// @Param id path string true "Note ID"
// @Success 200 {object} utils.SuccessResponse "note object"
// @Failure 401 {object} utils.ErrorResponse "unauthorized"
// @Failure 500 {object} utils.ErrorResponse "internal error"
// @Security ApiKeyAuth
// @Router /api/notes/{id} [get]
func (h *NoteHandler) FindOne(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("unautorized", c.Request.URL.Path))
		return
	}
	id := c.Param("id")
	note, err := h.noteService.FindOne(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	c.JSON(http.StatusOK, utils.NewSuccessResponse("note fetched succesfully", note, c.Request.URL.Path))
}

// Delete godoc
// @Summary Delete a note
// @Description Remove a note by its ID (must belong to the authenticated user)
// @Tags notes
// @Produce json
// @Param id path string true "Note ID"
// @Success 200 {object} utils.SuccessResponse "deletion confirmation"
// @Failure 401 {object} utils.ErrorResponse "unauthorized"
// @Failure 500 {object} utils.ErrorResponse "internal error"
// @Security ApiKeyAuth
// @Router /api/notes/{id} [delete]
func (h *NoteHandler) Delete(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("unautorized", c.Request.URL.Path))
		return
	}
	id := c.Param("id")
	err := h.noteService.Delete(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	c.JSON(http.StatusOK, utils.NewSuccessResponse("note deleted succesfully", nil, c.Request.URL.Path))

}

// Update godoc
// @Summary Update a note
// @Description Modify title, content or pinned flag of a note (must belong to the authenticated user)
// @Tags notes
// @Accept json
// @Produce json
// @Param id path string true "Note ID"
// @Param note body models.UpdateNoteRequest true "Updated fields"
// @Success 200 {object} utils.SuccessResponse "updated note"
// @Failure 401 {object} utils.ErrorResponse "unauthorized"
// @Failure 500 {object} utils.ErrorResponse "internal error"
// @Security ApiKeyAuth
// @Router /api/notes/{id} [put]
func (h *NoteHandler) Update(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("unautorized", c.Request.URL.Path))
		return
	}
	id := c.Param("id")
	var req models.UpdateNoteRequest
	if !helpers.BindJSON(c, &req) {
		return
	}
	note, err := h.noteService.Update(c.Request.Context(), id, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	c.JSON(http.StatusOK, utils.NewSuccessResponse("note updated succesfully", note, c.Request.URL.Path))
}
