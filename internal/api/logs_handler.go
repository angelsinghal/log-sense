package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/search"
)

func (h *Handler) SearchLogs(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	if h.LogSearch == nil || !h.LogSearch.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "log search is not configured"})
		return
	}

	filter, err := parseLogFilterQuery(c)
	filter.OrganizationID = claims.OrganizationID

	if writeLogFilterParseError(c, err) {
		return
	}

	q := search.LogSearchQuery{
		LogFilterQuery: filter,
	}

	if raw := c.Query("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
			return
		}
		q.Page = page
	}
	if raw := c.Query("page_size"); raw != "" {
		pageSize, err := strconv.Atoi(raw)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be a positive integer"})
			return
		}
		q.PageSize = pageSize
	}

	result, err := h.LogSearch.Search(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search logs"})
		return
	}
	if result.Items == nil {
		result.Items = []models.LogEvent{}
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) LogAnalytics(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	if h.LogSearch == nil || !h.LogSearch.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "log search is not configured"})
		return
	}

	filter, err := parseLogFilterQuery(c)
	filter.OrganizationID = claims.OrganizationID
	if writeLogFilterParseError(c, err) {
		return
	}

	result, err := h.LogSearch.Analytics(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load log analytics"})
		return
	}
	if result.Volume == nil {
		result.Volume = []search.VolumeBucket{}
	}
	if result.LevelCounts == nil {
		result.LevelCounts = []search.LevelBucket{}
	}

	c.JSON(http.StatusOK, result)
}
