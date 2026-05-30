package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/angelsinghal/logsense/internal/models"
)

var ErrAlertRuleNotFound = errors.New("alert rule not found")

func (p *PGPool) ListAlertRules(ctx context.Context, organizationID, serviceName string) ([]models.AlertRule, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT id, organization_id, name, metric_type, operator, threshold, service_name, enabled, created_at, updated_at
		FROM alert_rules
		WHERE organization_id = $1
		  AND ($2 = '' OR service_name IS NULL OR service_name = $2)
		ORDER BY created_at DESC
	`, organizationID, serviceName)
	if err != nil {
		return nil, fmt.Errorf("list alert rules: %w", err)
	}
	defer rows.Close()
	return scanAlertRules(rows)
}

func (p *PGPool) ListEnabledAlertRules(ctx context.Context, organizationID string) ([]models.AlertRule, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT id, organization_id, name, metric_type, operator, threshold, service_name, enabled, created_at, updated_at
		FROM alert_rules
		WHERE organization_id = $1 AND enabled = TRUE
		ORDER BY created_at ASC
	`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list enabled alert rules: %w", err)
	}
	defer rows.Close()
	return scanAlertRules(rows)
}

func (p *PGPool) GetAlertRuleByID(ctx context.Context, organizationID, id string) (models.AlertRule, error) {
	row := p.Pool.QueryRow(ctx, `
		SELECT id, organization_id, name, metric_type, operator, threshold, service_name, enabled, created_at, updated_at
		FROM alert_rules WHERE organization_id = $1 AND id = $2
	`, organizationID, id)

	rule, err := scanAlertRule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.AlertRule{}, ErrAlertRuleNotFound
		}
		return models.AlertRule{}, fmt.Errorf("get alert rule: %w", err)
	}
	return rule, nil
}

func (p *PGPool) CreateAlertRule(ctx context.Context, rule models.AlertRule) (models.AlertRule, error) {
	if rule.ID == "" {
		rule.ID = uuid.NewString()
	}

	row := p.Pool.QueryRow(ctx, `
		INSERT INTO alert_rules (id, organization_id, name, metric_type, operator, threshold, service_name, enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, organization_id, name, metric_type, operator, threshold, service_name, enabled, created_at, updated_at
	`,
		rule.ID,
		rule.OrganizationID,
		rule.Name,
		string(rule.MetricType),
		string(rule.Operator),
		rule.Threshold,
		rule.ServiceName,
		rule.Enabled,
	)

	created, err := scanAlertRule(row)
	if err != nil {
		return models.AlertRule{}, fmt.Errorf("create alert rule: %w", err)
	}
	return created, nil
}

func (p *PGPool) UpdateAlertRule(ctx context.Context, rule models.AlertRule) (models.AlertRule, error) {
	row := p.Pool.QueryRow(ctx, `
		UPDATE alert_rules
		SET name = $2, metric_type = $3, operator = $4, threshold = $5,
		    service_name = $6, enabled = $7, updated_at = NOW()
		WHERE organization_id = $8 AND id = $1
		RETURNING id, organization_id, name, metric_type, operator, threshold, service_name, enabled, created_at, updated_at
	`,
		rule.ID,
		rule.Name,
		string(rule.MetricType),
		string(rule.Operator),
		rule.Threshold,
		rule.ServiceName,
		rule.Enabled,
		rule.OrganizationID,
	)

	updated, err := scanAlertRule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.AlertRule{}, ErrAlertRuleNotFound
		}
		return models.AlertRule{}, fmt.Errorf("update alert rule: %w", err)
	}
	return updated, nil
}

func (p *PGPool) DeleteAlertRule(ctx context.Context, organizationID, id string) error {
	tag, err := p.Pool.Exec(ctx, `DELETE FROM alert_rules WHERE organization_id = $1 AND id = $2`, organizationID, id)
	if err != nil {
		return fmt.Errorf("delete alert rule: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrAlertRuleNotFound
	}
	return nil
}

func scanAlertRule(row rowScanner) (models.AlertRule, error) {
	var rule models.AlertRule
	var metricType, operator string
	err := row.Scan(
		&rule.ID,
		&rule.OrganizationID,
		&rule.Name,
		&metricType,
		&operator,
		&rule.Threshold,
		&rule.ServiceName,
		&rule.Enabled,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)
	if err != nil {
		return models.AlertRule{}, err
	}
	rule.MetricType = models.MetricType(metricType)
	rule.Operator = models.AlertOperator(operator)
	return rule, nil
}

func scanAlertRules(rows pgx.Rows) ([]models.AlertRule, error) {
	var rules []models.AlertRule
	for rows.Next() {
		rule, err := scanAlertRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func NormalizeServiceFilter(name string) string {
	return strings.TrimSpace(name)
}
