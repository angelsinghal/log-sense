package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/services"
)

type ObservabilityHandler struct {
	observability *services.ObservabilityService
}

func NewObservabilityHandler(observability *services.ObservabilityService) *ObservabilityHandler {
	return &ObservabilityHandler{observability: observability}
}

func (h *ObservabilityHandler) Dashboard(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	filter, err := parseObservabilityFilter(c, claims.OrganizationID)
	if writeLogFilterParseError(c, err) {
		return
	}

	dashboard, err := h.observability.GetDashboard(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load observability dashboard"})
		return
	}

	c.JSON(http.StatusOK, dashboard)
}

func parseObservabilityFilter(c *gin.Context, organizationID string) (services.ObservabilityFilter, error) {
	to := time.Now().UTC()
	from := to.Add(-24 * time.Hour)

	if raw := c.Query("from"); raw != "" {
		parsed, err := parseSearchTime(raw)
		if err != nil {
			return services.ObservabilityFilter{}, errInvalidFrom
		}
		from = parsed
	}
	if raw := c.Query("to"); raw != "" {
		parsed, err := parseSearchTime(raw)
		if err != nil {
			return services.ObservabilityFilter{}, errInvalidTo
		}
		to = parsed
	}

	return services.ObservabilityFilter{
		OrganizationID: organizationID,
		ServiceName: c.Query("service_name"),
		From:        from,
		To:          to,
	}, nil
}
