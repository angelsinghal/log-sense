package models

import (
	"encoding/json"
	"fmt"
	"time"
)

type LogLevel string

const (
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

type LogEvent struct {
	ID          string    `json:"id"`
	OrganizationID string `json:"organization_id,omitempty"`
	ServiceName string    `json:"service_name"`
	Level       LogLevel  `json:"level"`
	Message     string    `json:"message"`
	LatencyMs   float64   `json:"latency_ms"`
	StatusCode  int       `json:"status_code"`
	Timestamp   time.Time `json:"timestamp"`
}

type IngestLogEventRequest struct {
	Service    string   `json:"service" binding:"required"`
	Level      LogLevel `json:"level" binding:"required"`
	Message    string   `json:"message"`
	LatencyMs  float64  `json:"latency_ms"`
	StatusCode int      `json:"status_code"`
}

func (r *IngestLogEventRequest) Validate() error {
	if r.Service == "" {
		return fmt.Errorf("service is required")
	}
	switch r.Level {
	case LogLevelInfo, LogLevelWarn, LogLevelError:
	default:
		return fmt.Errorf("level must be info, warn, or error")
	}
	return nil
}

type QueuedLogEvent struct {
	ID          string    `json:"id"`
	OrganizationID string `json:"organization_id"`
	ServiceName string    `json:"service_name"`
	Level       LogLevel  `json:"level"`
	Message     string    `json:"message"`
	LatencyMs   float64   `json:"latency_ms"`
	StatusCode  int       `json:"status_code"`
	ReceivedAt  time.Time `json:"received_at"`
}

func QueuedFromIngest(req IngestLogEventRequest, organizationID, id string, receivedAt time.Time) QueuedLogEvent {
	return QueuedLogEvent{
		ID:          id,
		OrganizationID: organizationID,
		ServiceName: req.Service,
		Level:       req.Level,
		Message:     req.Message,
		LatencyMs:   req.LatencyMs,
		StatusCode:  req.StatusCode,
		ReceivedAt:  receivedAt,
	}
}

func (q QueuedLogEvent) ToLogEvent() LogEvent {
	ts := q.ReceivedAt
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	return LogEvent{
		ID:          q.ID,
		OrganizationID: q.OrganizationID,
		ServiceName: q.ServiceName,
		Level:       q.Level,
		Message:     q.Message,
		LatencyMs:   q.LatencyMs,
		StatusCode:  q.StatusCode,
		Timestamp:   ts,
	}
}

type LogMetric struct {
	ID           int64     `json:"id"`
	OrganizationID string  `json:"organization_id,omitempty"`
	ServiceName  string    `json:"service_name"`
	WindowStart  time.Time `json:"window_start"`
	WindowEnd    time.Time `json:"window_end"`
	RequestCount int       `json:"request_count"`
	ErrorCount   int       `json:"error_count"`
	P95LatencyMs float64   `json:"p95_latency_ms"`
	ErrorRate    float64   `json:"error_rate"`
	CreatedAt    time.Time `json:"created_at"`
}

type IncidentStatus string

const (
	IncidentStatusOpen     IncidentStatus = "open"
	IncidentStatusResolved IncidentStatus = "resolved"
)

type IncidentRawContext struct {
	Trigger         string               `json:"trigger"`
	PrimaryService  string               `json:"primary_service"`
	RelatedServices []string             `json:"related_services,omitempty"`
	Window          IncidentMetricWindow `json:"window"`
	Metrics         IncidentMetricValues `json:"metrics"`
	Thresholds      IncidentThresholds   `json:"thresholds"`
	AlertRule       *AlertRuleContext    `json:"alert_rule,omitempty"`
	DetectedAt      time.Time            `json:"detected_at"`
}

type AlertRuleContext struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	MetricType  string  `json:"metric_type"`
	Operator    string  `json:"operator"`
	Threshold   float64 `json:"threshold"`
}

type IncidentMetricWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type IncidentMetricValues struct {
	ErrorRate            float64 `json:"error_rate"`
	P95LatencyMs         float64 `json:"p95_latency_ms"`
	BaselineP95LatencyMs float64 `json:"baseline_p95_latency_ms,omitempty"`
	RequestCount         int     `json:"request_count,omitempty"`
	ErrorCount           int     `json:"error_count,omitempty"`
}

type IncidentThresholds struct {
	MetricType string  `json:"metric_type,omitempty"`
	Operator   string  `json:"operator,omitempty"`
	Threshold  float64 `json:"threshold,omitempty"`
}

type Incident struct {
	ID            string          `json:"id"`
	OrganizationID string         `json:"organization_id,omitempty"`
	ServiceName   string          `json:"service_name"`
	IncidentType  string          `json:"incident_type"`
	Status        IncidentStatus  `json:"status"`
	Title         string          `json:"title"`
	RawContext    json.RawMessage `json:"raw_context"`
	AISummary     *string         `json:"ai_summary,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	ResolvedAt    *time.Time      `json:"resolved_at,omitempty"`
}

type HealthResponse struct {
	Status     string `json:"status"`
	Postgres   string `json:"postgres"`
	Redis      string `json:"redis"`
	OpenSearch string `json:"opensearch,omitempty"`
}

type IngestResponse struct {
	Queued bool `json:"queued"`
}
