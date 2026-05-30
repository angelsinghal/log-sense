package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/api/httputil"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/services"
)

type AlertRulesHandler struct {
	rules *services.AlertRuleService
}

func NewAlertRulesHandler(rules *services.AlertRuleService) *AlertRulesHandler {
	return &AlertRulesHandler{rules: rules}
}

func (h *AlertRulesHandler) List(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	service := c.Query("service_name")
	rules, err := h.rules.List(c.Request.Context(), claims.OrganizationID, service)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	if rules == nil {
		rules = []models.AlertRule{}
	}
	c.JSON(http.StatusOK, rules)
}

func (h *AlertRulesHandler) Get(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	rule, err := h.rules.GetByID(c.Request.Context(), claims.OrganizationID, c.Param("id"))
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, rule)
}

func (h *AlertRulesHandler) Create(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	var req models.CreateAlertRuleRequest
	if !httputil.BindJSON(c, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		httputil.HandleError(c, err)
		return
	}

	rule, err := h.rules.Create(c.Request.Context(), claims.OrganizationID, req)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, rule)
}

func (h *AlertRulesHandler) Update(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	var req models.UpdateAlertRuleRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	existing, err := h.rules.GetByID(c.Request.Context(), claims.OrganizationID, c.Param("id"))
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	if err := req.Validate(existing); err != nil {
		httputil.HandleError(c, err)
		return
	}

	rule, err := h.rules.Update(c.Request.Context(), claims.OrganizationID, c.Param("id"), req)
	if err != nil {
		httputil.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, rule)
}

func (h *AlertRulesHandler) Delete(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		httputil.JSONError(c, http.StatusUnauthorized, "authentication required")
		return
	}

	if err := h.rules.Delete(c.Request.Context(), claims.OrganizationID, c.Param("id")); err != nil {
		httputil.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
