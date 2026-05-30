package models

import "time"

type ObservabilityDashboard struct {
	Services  []string               `json:"services"`
	Summary   ObservabilitySummary   `json:"summary"`
	Metrics   []MetricTimePoint      `json:"metrics"`
	Incidents []IncidentTrendPoint   `json:"incidents"`
}

type ObservabilitySummary struct {
	OpenIncidents     int64   `json:"open_incidents"`
	TotalRequests     int64   `json:"total_requests"`
	AvgErrorRate      float64 `json:"avg_error_rate"`
	LatestP95LatencyMs float64 `json:"latest_p95_latency_ms"`
}

type MetricTimePoint struct {
	Timestamp    time.Time `json:"timestamp"`
	RequestCount int       `json:"request_count"`
	ErrorRate    float64   `json:"error_rate"`
	P95LatencyMs float64   `json:"p95_latency_ms"`
}

type IncidentTrendPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Created   int64     `json:"created"`
	Resolved  int64     `json:"resolved"`
}
