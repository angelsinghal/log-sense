package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/api/httputil"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) RegisterAdmin(c *gin.Context) {
	var req models.RegisterAdminRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	profile, token, expires, err := h.authService.RegisterAdmin(c.Request.Context(), req)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}

	cfg := h.authService.CookieConfig()
	auth.SetAuthCookie(c.Writer, cfg, token, expires)
	c.JSON(http.StatusCreated, profile)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	profile, token, expires, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}

	cfg := h.authService.CookieConfig()
	auth.SetAuthCookie(c.Writer, cfg, token, expires)
	c.JSON(http.StatusOK, profile)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	cfg := h.authService.CookieConfig()
	auth.ClearAuthCookie(c.Writer, cfg)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	profile, err := h.authService.GetProfile(c.Request.Context(), claims.UserID)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, profile)
}
