package worker

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/shahzad/logsense/internal/ai"
	"github.com/shahzad/logsense/internal/db"
	"github.com/shahzad/logsense/internal/models"
)

const (
	ErrorRateThreshold       = 0.05
	LatencyMultiplierThreshold = 2.0
	BaselineWindowCount      = 10
	DrainBatchSize           = 500
)

type Worker struct {
	PG          *db.PGPool
	Redis       *db.RedisClient
	Summarizer  ai.Summarizer
	interval    time.Duration
	logger      *slog.Logger
}

func New(pg *db.PGPool, redis *db.RedisClient, summarizer ai.Summarizer, interval time.Duration, logger *slog.Logger) *Worker {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Worker{
		PG:         pg,
		Redis:      redis,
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
			w.runCycle(ctx)
		}
	}
}

func (w *Worker) runCycle(ctx context.Context) {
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
	}

	byService := groupByService(events)
	for serviceName, serviceEvents := range byService {
		metric := aggregate(serviceName, serviceEvents, windowStart, windowEnd)

		if err := w.PG.InsertLogMetric(ctx, metric); err != nil {
			w.logger.Error("insert log metric failed", "service", serviceName, "error", err)
			continue
		}

		w.detectAnomalies(ctx, metric)
	}

	w.logger.Info("worker cycle complete", "events", len(events), "services", len(byService))
}

func groupByService(events []models.LogEvent) map[string][]models.LogEvent {
	grouped := make(map[string][]models.LogEvent)
	for _, event := range events {
		grouped[event.ServiceName] = append(grouped[event.ServiceName], event)
	}
	return grouped
}

func aggregate(serviceName string, events []models.LogEvent, windowStart, windowEnd time.Time) models.LogMetric {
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
		ServiceName:  serviceName,
		WindowStart:  windowStart,
		WindowEnd:    windowEnd,
		RequestCount: total,
		ErrorCount:   errorCount,
		P95LatencyMs: p95,
		ErrorRate:    errorRate,
	}
}

func (w *Worker) detectAnomalies(ctx context.Context, metric models.LogMetric) {
	if metric.ErrorRate > ErrorRateThreshold {
		rawContext, err := json.Marshal(buildRawContext(metric, "high_error_rate", 0))
		if err != nil {
			w.logger.Error("marshal error rate raw context failed", "service", metric.ServiceName, "error", err)
		} else {
			w.maybeCreateIncident(ctx, metric, "high_error_rate", rawContext)
		}
	}

	baseline, err := w.PG.GetRecentMetricBaseline(ctx, metric.ServiceName, BaselineWindowCount)
	if err != nil {
		w.logger.Error("fetch metric baseline failed", "service", metric.ServiceName, "error", err)
		return
	}

	if baseline > 0 && metric.P95LatencyMs > baseline*LatencyMultiplierThreshold {
		rawContext, err := json.Marshal(buildRawContext(metric, "high_latency", baseline))
		if err != nil {
			w.logger.Error("marshal latency raw context failed", "service", metric.ServiceName, "error", err)
			return
		}
		w.maybeCreateIncident(ctx, metric, "high_latency", rawContext)
	}
}

func (w *Worker) maybeCreateIncident(ctx context.Context, metric models.LogMetric, incidentType string, rawContext []byte) {
	exists, err := w.PG.GetOpenIncidentExists(ctx, metric.ServiceName, incidentType)
	if err != nil {
		w.logger.Error("check open incident failed", "service", metric.ServiceName, "type", incidentType, "error", err)
		return
	}
	if exists {
		w.logger.Info("open incident already exists", "service", metric.ServiceName, "type", incidentType)
		return
	}

	incident := models.Incident{
		ID:           uuid.NewString(),
		ServiceName:  metric.ServiceName,
		IncidentType: incidentType,
		Status:       models.IncidentStatusOpen,
		Title:        incidentTitle(metric.ServiceName, incidentType),
		RawContext:   rawContext,
		AISummary:    nil,
	}

	if err := w.PG.InsertIncident(ctx, incident); err != nil {
		w.logger.Error("insert incident failed", "service", metric.ServiceName, "type", incidentType, "error", err)
		return
	}

	w.logger.Info("incident created", "id", incident.ID, "service", metric.ServiceName, "type", incidentType)
	w.summarizeIncident(ctx, incident.ID, rawContext)
}

func (w *Worker) summarizeIncident(ctx context.Context, incidentID string, rawContext []byte) {
	if w.Summarizer == nil {
		return
	}

	summary, err := w.Summarizer.SummarizeIncident(ctx, string(rawContext))
	if err != nil {
		w.logger.Warn("ai summary skipped", "incident_id", incidentID, "error", err)
		return
	}

	if err := w.PG.UpdateIncidentSummary(ctx, incidentID, summary); err != nil {
		w.logger.Error("failed to store ai summary", "incident_id", incidentID, "error", err)
		return
	}

	w.logger.Info("ai summary stored", "incident_id", incidentID)
}

func buildRawContext(metric models.LogMetric, trigger string, baseline float64) models.IncidentRawContext {
	return models.IncidentRawContext{
		Trigger:         trigger,
		PrimaryService:  metric.ServiceName,
		RelatedServices: []string{metric.ServiceName},
		Window: models.IncidentMetricWindow{
			Start: metric.WindowStart,
			End:   metric.WindowEnd,
		},
		Metrics: models.IncidentMetricValues{
			ErrorRate:            metric.ErrorRate,
			P95LatencyMs:         metric.P95LatencyMs,
			BaselineP95LatencyMs: baseline,
			RequestCount:         metric.RequestCount,
			ErrorCount:           metric.ErrorCount,
		},
		Thresholds: models.IncidentThresholds{
			MaxErrorRate:      ErrorRateThreshold,
			LatencyMultiplier: LatencyMultiplierThreshold,
		},
		DetectedAt: time.Now().UTC(),
	}
}

func incidentTitle(serviceName, incidentType string) string {
	switch incidentType {
	case "high_error_rate":
		return "High error rate on " + serviceName
	case "high_latency":
		return "High latency on " + serviceName
	default:
		return "Anomaly on " + serviceName
	}
}
