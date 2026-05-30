package services

import (
	"context"
	"time"

	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
)

type ObservabilityService struct {
	pg *db.PGPool
}

func NewObservabilityService(pg *db.PGPool) *ObservabilityService {
	return &ObservabilityService{pg: pg}
}

type ObservabilityFilter struct {
	OrganizationID string
	ServiceName string
	From        time.Time
	To          time.Time
}

func (s *ObservabilityService) GetDashboard(ctx context.Context, filter ObservabilityFilter) (models.ObservabilityDashboard, error) {
	from := filter.From.UTC()
	to := filter.To.UTC()
	if to.Before(from) {
		to = from.Add(24 * time.Hour)
	}

	services, err := s.pg.ListMetricServices(ctx, filter.OrganizationID)
	if err != nil {
		return models.ObservabilityDashboard{}, err
	}

	metrics, err := s.pg.GetMetricsTimeSeries(ctx, filter.OrganizationID, filter.ServiceName, from, to, 500)
	if err != nil {
		return models.ObservabilityDashboard{}, err
	}

	incidents, err := s.pg.GetIncidentTrend(ctx, filter.OrganizationID, filter.ServiceName, from, to)
	if err != nil {
		return models.ObservabilityDashboard{}, err
	}

	openCount, err := s.pg.CountOpenIncidents(ctx, filter.OrganizationID, filter.ServiceName)
	if err != nil {
		return models.ObservabilityDashboard{}, err
	}

	summary := buildSummary(metrics, openCount)
	if metrics == nil {
		metrics = []models.MetricTimePoint{}
	}
	if incidents == nil {
		incidents = []models.IncidentTrendPoint{}
	}
	if services == nil {
		services = []string{}
	}

	return models.ObservabilityDashboard{
		Services:  services,
		Summary:   summary,
		Metrics:   metrics,
		Incidents: incidents,
	}, nil
}

func buildSummary(metrics []models.MetricTimePoint, openIncidents int64) models.ObservabilitySummary {
	summary := models.ObservabilitySummary{OpenIncidents: openIncidents}
	if len(metrics) == 0 {
		return summary
	}

	var totalRequests int64
	var errorSum float64
	for _, m := range metrics {
		totalRequests += int64(m.RequestCount)
		errorSum += m.ErrorRate
	}
	summary.TotalRequests = totalRequests
	summary.AvgErrorRate = errorSum / float64(len(metrics))
	summary.LatestP95LatencyMs = metrics[len(metrics)-1].P95LatencyMs
	return summary
}
