package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/metrics"
	"github.com/angelsinghal/logsense/internal/middleware"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/search"
)

type Handler struct {
	PG        *db.PGPool
	Redis     *db.RedisClient
	LogSearch search.LogSearcher
}

func NewHandler(pg *db.PGPool, redis *db.RedisClient, logSearch search.LogSearcher) *Handler {
	return &Handler{
		PG:        pg,
		Redis:     redis,
		LogSearch: logSearch,
	}
}

func (h *Handler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Readiness(c *gin.Context) {
	h.writeHealth(c, true)
}

func (h *Handler) Health(c *gin.Context) {
	h.writeHealth(c, true)
}

func (h *Handler) writeHealth(c *gin.Context, strict bool) {
	resp := models.HealthResponse{
		Status:   "ok",
		Postgres: "up",
		Redis:    "up",
	}

	if err := h.PG.Ping(c.Request.Context()); err != nil {
		resp.Status = "degraded"
		resp.Postgres = "down"
	}

	if err := h.Redis.Ping(c.Request.Context()); err != nil {
		resp.Status = "degraded"
		resp.Redis = "down"
	}

	if h.LogSearch != nil && h.LogSearch.Enabled() {
		resp.OpenSearch = "up"
		if err := h.LogSearch.Ping(c.Request.Context()); err != nil {
			resp.OpenSearch = "down"
			if strict {
				resp.Status = "degraded"
			}
		}
	}

	if resp.Postgres == "down" || resp.Redis == "down" {
		c.JSON(http.StatusServiceUnavailable, resp)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Ingest(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var body struct {
		Service     string  `json:"service"`
		ServiceName string  `json:"service_name"`
		Level       string  `json:"level" binding:"required"`
		Message     string  `json:"message"`
		LatencyMs   float64 `json:"latency_ms"`
		StatusCode  int     `json:"status_code"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	serviceName := body.ServiceName
	if serviceName == "" {
		serviceName = body.Service
	}

	req := models.IngestLogEventRequest{
		Service:    serviceName,
		Level:      models.LogLevel(strings.ToLower(body.Level)),
		Message:    body.Message,
		LatencyMs:  body.LatencyMs,
		StatusCode: body.StatusCode,
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event := models.LogEvent{
		ID:             uuid.NewString(),
		OrganizationID: claims.OrganizationID,
		ServiceName:    req.Service,
		Level:          req.Level,
		Message:        req.Message,
		LatencyMs:      req.LatencyMs,
		StatusCode:     req.StatusCode,
		Timestamp:      time.Now().UTC(),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode event"})
		return
	}

	if err := h.Redis.PushLogEvent(c.Request.Context(), string(payload)); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "failed to queue event"})
		return
	}

	metrics.IngestEventsTotal.Add(1)
	c.JSON(http.StatusAccepted, models.IngestResponse{Queued: true})
}

func (h *Handler) ListIncidents(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	incidents, err := h.PG.GetIncidents(c.Request.Context(), claims.OrganizationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list incidents"})
		return
	}
	if incidents == nil {
		incidents = []models.Incident{}
	}
	c.JSON(http.StatusOK, incidents)
}

func (h *Handler) GetIncident(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incident id is required"})
		return
	}

	incident, err := h.PG.GetIncidentByID(c.Request.Context(), claims.OrganizationID, id)
	if err != nil {
		if errors.Is(err, db.ErrIncidentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get incident"})
		return
	}

	c.JSON(http.StatusOK, incident)
}

func (h *Handler) GetMetrics(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	limit := 50
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
			return
		}
		limit = parsed
	}

	metrics, err := h.PG.GetRecentMetrics(c.Request.Context(), claims.OrganizationID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get metrics"})
		return
	}
	if metrics == nil {
		metrics = []models.LogMetric{}
	}
	c.JSON(http.StatusOK, metrics)
}

func (h *Handler) ResolveIncident(c *gin.Context) {
	claims := middleware.MustClaims(c)
	if claims == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incident id is required"})
		return
	}

	if err := h.PG.ResolveIncident(c.Request.Context(), claims.OrganizationID, id); err != nil {
		if errors.Is(err, db.ErrIncidentNotOpen) {
			c.JSON(http.StatusConflict, gin.H{"error": "incident is not open or does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resolve incident"})
		return
	}

	incident, err := h.PG.GetIncidentByID(c.Request.Context(), claims.OrganizationID, id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": id, "status": models.IncidentStatusResolved})
		return
	}

	c.JSON(http.StatusOK, incident)
}
