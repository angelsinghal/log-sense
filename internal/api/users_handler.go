package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/api/httputil"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/services"
)

type UsersHandler struct {
	users *services.UserService
}

func NewUsersHandler(users *services.UserService) *UsersHandler {
	return &UsersHandler{users: users}
}

func (h *UsersHandler) ListUsers(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	users, err := h.users.ListUsers(c.Request.Context(), claims.OrganizationID)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	if users == nil {
		users = []models.UserResponse{}
	}

	c.JSON(http.StatusOK, users)
}

func (h *UsersHandler) CreateUser(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	var req models.CreateDeveloperRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	created, err := h.users.CreateDeveloper(c.Request.Context(), claims.OrganizationID, req)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, created)
}
