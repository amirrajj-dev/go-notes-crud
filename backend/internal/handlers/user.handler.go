package handlers

import (
	"net/http"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/configs"
	"github.com/amirrajj-dev/go-notes-crud/internal/helpers"
	"github.com/amirrajj-dev/go-notes-crud/internal/models"
	"github.com/amirrajj-dev/go-notes-crud/internal/services"
	"github.com/amirrajj-dev/go-notes-crud/internal/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	authService services.AuthService
}

func NewUserHandler(authService services.AuthService) *UserHandler {
	return &UserHandler{
		authService: authService,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with name and email and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.RegisterRequest true "User registration data"
// @Success 201 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if !helpers.BindJSON(c, &req) {
		return
	}
	user, token, err := h.authService.Register(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	var isSecure bool
	if configs.Configs.NODE_ENV == "production" {
		isSecure = true
	} else {
		isSecure = false
	}
	cookie := &http.Cookie{
		Name:     configs.Configs.COOKIE_NAME,
		Path:     "/",
		Value:    *token,
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(configs.Configs.JWT_EXPIRY_HOURS_REGISTER / time.Second),
	}
	c.SetCookie(cookie.Name, cookie.Value, cookie.MaxAge, cookie.Path, cookie.Domain, cookie.Secure, cookie.HttpOnly)
	c.JSON(http.StatusCreated, utils.NewSuccessResponse("registered succesfully", user, c.Request.URL.Path))
}

// Login godoc
// @Summary Login a user
// @Description Login a user with email and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.LoginRequest true "User login data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if !helpers.BindJSON(c, &req) {
		return
	}
	user, token, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	var isSecure bool
	if configs.Configs.NODE_ENV == "production" {
		isSecure = true
	} else {
		isSecure = false
	}
	cookie := &http.Cookie{
		Name:     configs.Configs.COOKIE_NAME,
		Path:     "/",
		Value:    *token,
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(configs.Configs.JWT_EXPIRY_HOURS_LOGIN / time.Second),
	}
	c.SetCookie(cookie.Name, cookie.Value, cookie.MaxAge, cookie.Path, cookie.Domain, cookie.Secure, cookie.HttpOnly)
	c.JSON(http.StatusCreated, utils.NewSuccessResponse("logged in succesfully", user, c.Request.URL.Path))
}

// GetMe godoc
// @Summary Get current user
// @Description Get the currently logged-in user
// @Tags users
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/auth/me [get]
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("unautorized", c.Request.URL.Path))
		return
	}
	user, err := h.authService.GetMe(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewErrorResponse(err.Error(), c.Request.URL.Path))
		return
	}
	c.JSON(http.StatusOK, utils.NewSuccessResponse("user fetched succesfully", user, c.Request.URL.Path))
}
