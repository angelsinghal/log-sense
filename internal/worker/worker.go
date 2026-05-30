package worker

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/angelsinghal/logsense/internal/ai"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/metrics"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/search"
)

const DrainBatchSize = 500

type Worker struct {
	PG         *db.PGPool
	Redis      *db.RedisClient
	LogSearch  search.LogSearcher
	Summarizer ai.Summarizer
	interval   time.Duration
	logger     *slog.Logger
}

func New(pg *db.PGPool, redis *db.RedisClient, logSearch search.LogSearcher, summarizer ai.Summarizer, interval time.Duration, logger *slog.Logger) *Worker {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Worker{
		PG:         pg,
		Redis:      redis,
		LogSearch:  logSearch,
		Summarizer: summarizer,
		interval:   interval,
		logger:     logger,
	}
}

func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.logger.Info("worker started", "interval", w.interval.String())

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("worker stopped")
			return
		case <-ticker.C:
			RunWithRecovery(w.logger, "log_processor", func() {
				w.runCycle(ctx)
			})
		}
	}
}

func (w *Worker) runCycle(ctx context.Context) {
	metrics.WorkerCyclesTotal.Add(1)
	windowEnd := time.Now().UTC().Truncate(time.Second)
	windowStart := windowEnd.Add(-w.interval)

	rawEvents, err := w.Redis.DrainEvents(ctx, DrainBatchSize)
	if err != nil {
		w.logger.Error("drain redis queue failed", "error", err)
		return
	}
	if len(rawEvents) == 0 {
		w.logger.Debug("no events in queue")
		return
	}

	events := make([]models.LogEvent, 0, len(rawEvents))
	for i, raw := range rawEvents {
		var event models.LogEvent
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			w.logger.Warn("skipping malformed queue event", "index", i, "error", err)
			continue
		}
		if event.ID == "" {
			event.ID = uuid.NewString()
		}
		if event.ServiceName == "" {
			w.logger.Warn("skipping event with empty service_name", "index", i)
			continue
		}
		if event.OrganizationID == "" {
			w.logger.Warn("skipping event with empty organization_id", "index", i)
			continue
		}
		if event.Timestamp.IsZero() {
			event.Timestamp = time.Now().UTC()
		}
		events = append(events, event)
	}

	if len(events) == 0 {
		return
	}

	if err := w.PG.BulkInsertLogEvents(ctx, events); err != nil {
		w.logger.Error("bulk insert log events failed", "error", err, "count", len(events))
		return
	}

	if w.LogSearch != nil && w.LogSearch.Enabled() {
		if err := w.LogSearch.IndexEvents(ctx, events); err != nil {
			w.logger.Warn("opensearch index failed", "error", err, "count", len(events))
		} else {
			w.logger.Debug("opensearch index complete", "count", len(events))
		}
	}

	grouped := groupByTenantAndService(events)
	for key, serviceEvents := range grouped {
		metric := aggregate(key.OrganizationID, key.ServiceName, serviceEvents, windowStart, windowEnd)

		if err := w.PG.InsertLogMetric(ctx, metric); err != nil {
			w.logger.Error("insert log metric failed", "organization_id", key.OrganizationID, "service", key.ServiceName, "error", err)
			continue
		}

		w.detectAnomalies(ctx, metric)
	}

	w.logger.Info("worker cycle complete", "events", len(events), "service_groups", len(grouped))
}

type tenantServiceKey struct {
	OrganizationID string
	ServiceName    string
}

func groupByTenantAndService(events []models.LogEvent) map[tenantServiceKey][]models.LogEvent {
	grouped := make(map[tenantServiceKey][]models.LogEvent)
	for _, event := range events {
		key := tenantServiceKey{
			OrganizationID: event.OrganizationID,
			ServiceName:    event.ServiceName,
		}
		grouped[key] = append(grouped[key], event)
	}
	return grouped
}

func aggregate(organizationID, serviceName string, events []models.LogEvent, windowStart, windowEnd time.Time) models.LogMetric {
	total := len(events)
	errorCount := 0
	latencies := make([]float64, 0, total)

	for _, event := range events {
		if event.Level == models.LogLevelError || event.StatusCode >= 500 {
			errorCount++
		}
		if event.LatencyMs > 0 {
			latencies = append(latencies, event.LatencyMs)
		}
	}

	sort.Float64s(latencies)

	var p95 float64
	if len(latencies) > 0 {
		idx := int(math.Ceil(0.95*float64(len(latencies)))) - 1
		if idx < 0 {
			idx = 0
		}
		p95 = latencies[idx]
	}

	errorRate := 0.0
	if total > 0 {
		errorRate = float64(errorCount) / float64(total)
	}

	return models.LogMetric{
		OrganizationID: organizationID,
		ServiceName:    serviceName,
		WindowStart:    windowStart,
		WindowEnd:      windowEnd,
		RequestCount:   total,
		ErrorCount:     errorCount,
		P95LatencyMs:   p95,
		ErrorRate:      errorRate,
	}
}

func (w *Worker) detectAnomalies(ctx context.Context, metric models.LogMetric) {
	rules, err := w.PG.ListEnabledAlertRules(ctx, metric.OrganizationID)
	if err != nil {
		w.logger.Error("fetch alert rules failed", "error", err)
		return
	}

	for _, rule := range rules {
		if !evaluateRule(rule, metric) {
			continue
		}

		incidentType := ruleIncidentType(rule.ID)
		rawContext, err := json.Marshal(buildRuleRawContext(metric, rule))
		if err != nil {
			w.logger.Error("marshal alert rule raw context failed", "rule_id", rule.ID, "error", err)
			continue
		}
		w.maybeCreateIncident(ctx, metric, incidentType, rawContext, rule)
	}
}

func (w *Worker) maybeCreateIncident(ctx context.Context, metric models.LogMetric, incidentType string, rawContext []byte, rule models.AlertRule) {
	exists, err := w.PG.GetOpenIncidentExists(ctx, metric.OrganizationID, metric.ServiceName, incidentType)
	if err != nil {
		w.logger.Error("check open incident failed", "service", metric.ServiceName, "type", incidentType, "error", err)
		return
	}
	if exists {
		w.logger.Info("open incident already exists", "service", metric.ServiceName, "type", incidentType)
		return
	}

	incident := models.Incident{
		ID:             uuid.NewString(),
		OrganizationID: metric.OrganizationID,
		ServiceName:    metric.ServiceName,
		IncidentType:   incidentType,
		Status:         models.IncidentStatusOpen,
		Title:          incidentTitle(metric.ServiceName, rule),
		RawContext:     rawContext,
		AISummary:      nil,
	}

	if err := w.PG.InsertIncident(ctx, incident); err != nil {
		w.logger.Error("insert incident failed", "service", metric.ServiceName, "type", incidentType, "error", err)
		return
	}

	if err := w.PG.EnqueueIncidentNotification(ctx, incident.ID); err != nil {
		w.logger.Error("enqueue incident notification failed", "incident_id", incident.ID, "error", err)
	}

	w.logger.Info("incident created", "id", incident.ID, "service", metric.ServiceName, "type", incidentType)
	w.summarizeIncident(ctx, incident.OrganizationID, incident.ID, rawContext)
}

func (w *Worker) summarizeIncident(ctx context.Context, organizationID, incidentID string, rawContext []byte) {
	if w.Summarizer == nil {
		return
	}

	summary, err := w.Summarizer.SummarizeIncident(ctx, string(rawContext))
	if err != nil {
		w.logger.Warn("ai summary skipped", "incident_id", incidentID, "error", err)
		return
	}

	if err := w.PG.UpdateIncidentSummary(ctx, organizationID, incidentID, summary); err != nil {
		w.logger.Error("failed to store ai summary", "incident_id", incidentID, "error", err)
		return
	}

	w.logger.Info("ai summary stored", "incident_id", incidentID)
}

func buildRuleRawContext(metric models.LogMetric, rule models.AlertRule) models.IncidentRawContext {
	return models.IncidentRawContext{
		Trigger:         string(rule.MetricType),
		PrimaryService:  metric.ServiceName,
		RelatedServices: []string{metric.ServiceName},
		Window: models.IncidentMetricWindow{
			Start: metric.WindowStart,
			End:   metric.WindowEnd,
		},
		Metrics: models.IncidentMetricValues{
			ErrorRate:    metric.ErrorRate,
			P95LatencyMs: metric.P95LatencyMs,
			RequestCount: metric.RequestCount,
			ErrorCount:   metric.ErrorCount,
		},
		Thresholds: models.IncidentThresholds{
			MetricType: string(rule.MetricType),
			Operator:   string(rule.Operator),
			Threshold:  rule.Threshold,
		},
		AlertRule: &models.AlertRuleContext{
			ID:         rule.ID,
			Name:       rule.Name,
			MetricType: string(rule.MetricType),
			Operator:   string(rule.Operator),
			Threshold:  rule.Threshold,
		},
		DetectedAt: time.Now().UTC(),
	}
}

func incidentTitle(serviceName string, rule models.AlertRule) string {
	return rule.Name + " on " + serviceName
}
