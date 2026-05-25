package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shahzad/logsense/internal/models"
)

var (
	ErrIncidentNotFound = errors.New("incident not found")
	ErrIncidentNotOpen  = errors.New("incident not open or not found")
)

const logEventCols = 7

func (p *PGPool) BulkInsertLogEvents(ctx context.Context, events []models.LogEvent) error {
	if len(events) == 0 {
		return nil
	}

	placeholders := make([]string, 0, len(events))
	args := make([]any, 0, len(events)*logEventCols)

	for i, e := range events {
		base := i*logEventCols + 1
		placeholders = append(placeholders, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			base, base+1, base+2, base+3, base+4, base+5, base+6,
		))

		ts := e.Timestamp
		if ts.IsZero() {
			ts = time.Now().UTC()
		}

		args = append(args,
			e.ID,
			e.ServiceName,
			string(e.Level),
			e.Message,
			e.LatencyMs,
			e.StatusCode,
			ts,
		)
	}

	query := `
		INSERT INTO log_events (id, service_name, level, message, latency_ms, status_code, timestamp)
		VALUES ` + strings.Join(placeholders, ",") + `
		ON CONFLICT (id) DO NOTHING`

	_, err := p.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("bulk insert log_events: %w", err)
	}
	return nil
}

func (p *PGPool) InsertLogMetric(ctx context.Context, metric models.LogMetric) error {
	_, err := p.Pool.Exec(ctx, `
		INSERT INTO log_metrics (
			service_name, window_start, window_end,
			request_count, error_count, p95_latency_ms, error_rate
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (service_name, window_start, window_end)
		DO UPDATE SET
			request_count = EXCLUDED.request_count,
			error_count = EXCLUDED.error_count,
			p95_latency_ms = EXCLUDED.p95_latency_ms,
			error_rate = EXCLUDED.error_rate,
			created_at = NOW()
	`,
		metric.ServiceName,
		metric.WindowStart,
		metric.WindowEnd,
		metric.RequestCount,
		metric.ErrorCount,
		metric.P95LatencyMs,
		metric.ErrorRate,
	)
	if err != nil {
		return fmt.Errorf("insert log_metric: %w", err)
	}
	return nil
}

func (p *PGPool) GetRecentMetricBaseline(ctx context.Context, serviceName string, windowCount int) (float64, error) {
	if windowCount <= 0 {
		windowCount = 10
	}

	var baseline float64
	err := p.Pool.QueryRow(ctx, `
		SELECT COALESCE(AVG(p95_latency_ms), 0)
		FROM (
			SELECT p95_latency_ms
			FROM log_metrics
			WHERE service_name = $1
			ORDER BY window_end DESC
			LIMIT $2
		) recent
	`, serviceName, windowCount).Scan(&baseline)
	if err != nil {
		return 0, fmt.Errorf("recent metric baseline: %w", err)
	}
	return baseline, nil
}

func (p *PGPool) GetRecentMetrics(ctx context.Context, limit int) ([]models.LogMetric, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := p.Pool.Query(ctx, `
		SELECT id, service_name, window_start, window_end,
		       request_count, error_count, p95_latency_ms, error_rate, created_at
		FROM log_metrics
		ORDER BY window_end DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("get recent metrics: %w", err)
	}
	defer rows.Close()

	return scanLogMetrics(rows)
}

func (p *PGPool) GetOpenIncidentExists(ctx context.Context, serviceName, incidentType string) (bool, error) {
	var exists bool
	err := p.Pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM incidents
			WHERE service_name = $1
			  AND incident_type = $2
			  AND status = 'open'
		)
	`, serviceName, incidentType).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("get open incident exists: %w", err)
	}
	return exists, nil
}

func (p *PGPool) InsertIncident(ctx context.Context, incident models.Incident) error {
	status := string(incident.Status)
	if status == "" {
		status = string(models.IncidentStatusOpen)
	}

	_, err := p.Pool.Exec(ctx, `
		INSERT INTO incidents (
			id, service_name, incident_type, status, title, raw_context, ai_summary
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
	`,
		incident.ID,
		incident.ServiceName,
		incident.IncidentType,
		status,
		incident.Title,
		incident.RawContext,
		incident.AISummary,
	)
	if err != nil {
		return fmt.Errorf("insert incident: %w", err)
	}
	return nil
}

func (p *PGPool) UpdateIncidentSummary(ctx context.Context, incidentID, summary string) error {
	tag, err := p.Pool.Exec(ctx, `
		UPDATE incidents SET ai_summary = $2 WHERE id = $1
	`, incidentID, summary)
	if err != nil {
		return fmt.Errorf("update incident summary: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrIncidentNotFound
	}
	return nil
}

func (p *PGPool) ResolveIncident(ctx context.Context, incidentID string) error {
	tag, err := p.Pool.Exec(ctx, `
		UPDATE incidents
		SET status = 'resolved', resolved_at = NOW()
		WHERE id = $1 AND status = 'open'
	`, incidentID)
	if err != nil {
		return fmt.Errorf("resolve incident: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrIncidentNotOpen
	}
	return nil
}

func (p *PGPool) GetIncidents(ctx context.Context) ([]models.Incident, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT id, service_name, incident_type, status, title,
		       raw_context, ai_summary, created_at, resolved_at
		FROM incidents
		ORDER BY created_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("get incidents: %w", err)
	}
	defer rows.Close()

	return scanIncidents(rows)
}

func (p *PGPool) GetIncidentByID(ctx context.Context, id string) (*models.Incident, error) {
	row := p.Pool.QueryRow(ctx, `
		SELECT id, service_name, incident_type, status, title,
		       raw_context, ai_summary, created_at, resolved_at
		FROM incidents
		WHERE id = $1
	`, id)

	incident, err := scanIncident(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncidentNotFound
		}
		return nil, fmt.Errorf("get incident by id: %w", err)
	}
	return &incident, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanIncident(row rowScanner) (models.Incident, error) {
	var incident models.Incident
	var status string
	err := row.Scan(
		&incident.ID,
		&incident.ServiceName,
		&incident.IncidentType,
		&status,
		&incident.Title,
		&incident.RawContext,
		&incident.AISummary,
		&incident.CreatedAt,
		&incident.ResolvedAt,
	)
	if err != nil {
		return models.Incident{}, err
	}
	incident.Status = models.IncidentStatus(status)
	return incident, nil
}

func scanIncidents(rows pgx.Rows) ([]models.Incident, error) {
	var incidents []models.Incident
	for rows.Next() {
		incident, err := scanIncident(rows)
		if err != nil {
			return nil, err
		}
		incidents = append(incidents, incident)
	}
	return incidents, rows.Err()
}

func scanLogMetrics(rows pgx.Rows) ([]models.LogMetric, error) {
	var metrics []models.LogMetric
	for rows.Next() {
		var m models.LogMetric
		if err := rows.Scan(
			&m.ID,
			&m.ServiceName,
			&m.WindowStart,
			&m.WindowEnd,
			&m.RequestCount,
			&m.ErrorCount,
			&m.P95LatencyMs,
			&m.ErrorRate,
			&m.CreatedAt,
		); err != nil {
			return nil, err
		}
		metrics = append(metrics, m)
	}
	return metrics, rows.Err()
}
