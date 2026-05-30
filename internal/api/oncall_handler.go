package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/api/httputil"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/services"
)

type OnCallHandler struct {
	oncall *services.OnCallService
}

func NewOnCallHandler(oncall *services.OnCallService) *OnCallHandler {
	return &OnCallHandler{oncall: oncall}
}

func (h *OnCallHandler) CreateSchedule(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	var req models.CreateOnCallScheduleRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	created, err := h.oncall.CreateSchedule(c.Request.Context(), claims.OrganizationID, req)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *OnCallHandler) ListSchedules(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	schedules, err := h.oncall.ListSchedules(c.Request.Context(), claims.OrganizationID)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	if schedules == nil {
		schedules = []models.OnCallSchedule{}
	}
	c.JSON(http.StatusOK, schedules)
}
