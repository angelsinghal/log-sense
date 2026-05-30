package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/angelsinghal/logsense/internal/models"
)

func (p *PGPool) ListMetricServices(ctx context.Context, organizationID string) ([]string, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT DISTINCT service_name FROM log_metrics WHERE organization_id = $1
		UNION
		SELECT DISTINCT service_name FROM incidents WHERE organization_id = $1
		ORDER BY 1
	`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list metric services: %w", err)
	}
	defer rows.Close()

	var services []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		services = append(services, name)
	}
	return services, rows.Err()
}

func (p *PGPool) GetMetricsTimeSeries(
	ctx context.Context,
	organizationID string,
	serviceName string,
	from, to time.Time,
	limit int,
) ([]models.MetricTimePoint, error) {
	if limit <= 0 {
		limit = 500
	}

	var rows pgx.Rows
	var err error

	if serviceName != "" {
		rows, err = p.Pool.Query(ctx, `
			SELECT window_end, request_count, error_rate, p95_latency_ms
			FROM log_metrics
			WHERE organization_id = $1 AND window_end >= $2 AND window_end <= $3 AND service_name = $4
			ORDER BY window_end ASC
			LIMIT $5
		`, organizationID, from.UTC(), to.UTC(), serviceName, limit)
	} else {
		rows, err = p.Pool.Query(ctx, `
			SELECT window_end, request_count, error_rate, p95_latency_ms
			FROM log_metrics
			WHERE organization_id = $1 AND window_end >= $2 AND window_end <= $3
			ORDER BY window_end ASC
			LIMIT $4
		`, organizationID, from.UTC(), to.UTC(), limit)
	}
	if err != nil {
		return nil, fmt.Errorf("metrics time series: %w", err)
	}
	defer rows.Close()

	var points []models.MetricTimePoint
	for rows.Next() {
		var point models.MetricTimePoint
		if err := rows.Scan(&point.Timestamp, &point.RequestCount, &point.ErrorRate, &point.P95LatencyMs); err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, rows.Err()
}

func (p *PGPool) GetIncidentTrend(
	ctx context.Context,
	organizationID string,
	serviceName string,
	from, to time.Time,
) ([]models.IncidentTrendPoint, error) {
	var rows pgx.Rows
	var err error

	if serviceName != "" {
		rows, err = p.Pool.Query(ctx, `
			SELECT
				bucket,
				COALESCE(SUM(created), 0)::bigint,
				COALESCE(SUM(resolved), 0)::bigint
			FROM (
				SELECT date_trunc('hour', created_at) AS bucket, 1 AS created, 0 AS resolved
				FROM incidents
				WHERE organization_id = $1 AND created_at >= $2 AND created_at <= $3 AND service_name = $4
				UNION ALL
				SELECT date_trunc('hour', resolved_at) AS bucket, 0 AS created, 1 AS resolved
				FROM incidents
				WHERE resolved_at IS NOT NULL
				  AND organization_id = $1 AND resolved_at >= $2 AND resolved_at <= $3 AND service_name = $4
			) combined
			GROUP BY bucket
			ORDER BY bucket ASC
		`, organizationID, from.UTC(), to.UTC(), serviceName)
	} else {
		rows, err = p.Pool.Query(ctx, `
			SELECT
				bucket,
				COALESCE(SUM(created), 0)::bigint,
				COALESCE(SUM(resolved), 0)::bigint
			FROM (
				SELECT date_trunc('hour', created_at) AS bucket, 1 AS created, 0 AS resolved
				FROM incidents
				WHERE organization_id = $1 AND created_at >= $2 AND created_at <= $3
				UNION ALL
				SELECT date_trunc('hour', resolved_at) AS bucket, 0 AS created, 1 AS resolved
				FROM incidents
				WHERE resolved_at IS NOT NULL
				  AND organization_id = $1 AND resolved_at >= $2 AND resolved_at <= $3
			) combined
			GROUP BY bucket
			ORDER BY bucket ASC
		`, organizationID, from.UTC(), to.UTC())
	}
	if err != nil {
		return nil, fmt.Errorf("incident trend: %w", err)
	}
	defer rows.Close()

	var points []models.IncidentTrendPoint
	for rows.Next() {
		var point models.IncidentTrendPoint
		if err := rows.Scan(&point.Timestamp, &point.Created, &point.Resolved); err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, rows.Err()
}

func (p *PGPool) CountOpenIncidents(ctx context.Context, organizationID, serviceName string) (int64, error) {
	var count int64
	var err error

	if serviceName != "" {
		err = p.Pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM incidents WHERE organization_id = $1 AND status = 'open' AND service_name = $2
		`, organizationID, serviceName).Scan(&count)
	} else {
		err = p.Pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM incidents WHERE organization_id = $1 AND status = 'open'
		`, organizationID).Scan(&count)
	}
	if err != nil {
		return 0, fmt.Errorf("count open incidents: %w", err)
	}
	return count, nil
}
