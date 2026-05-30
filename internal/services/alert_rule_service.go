package services

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
)

type AlertRuleService struct {
	pg *db.PGPool
}

func NewAlertRuleService(pg *db.PGPool) *AlertRuleService {
	return &AlertRuleService{pg: pg}
}

func (s *AlertRuleService) List(ctx context.Context, organizationID, serviceFilter string) ([]models.AlertRule, error) {
	return s.pg.ListAlertRules(ctx, organizationID, db.NormalizeServiceFilter(serviceFilter))
}

func (s *AlertRuleService) GetByID(ctx context.Context, organizationID, id string) (models.AlertRule, error) {
	return s.pg.GetAlertRuleByID(ctx, organizationID, id)
}

func (s *AlertRuleService) Create(ctx context.Context, organizationID string, req models.CreateAlertRuleRequest) (models.AlertRule, error) {
	if err := req.Validate(); err != nil {
		return models.AlertRule{}, err
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	var serviceName *string
	if req.ServiceName != nil {
		trimmed := strings.TrimSpace(*req.ServiceName)
		if trimmed != "" {
			serviceName = &trimmed
		}
	}

	return s.pg.CreateAlertRule(ctx, models.AlertRule{
		ID:             uuid.NewString(),
		OrganizationID: organizationID,
		Name:           strings.TrimSpace(req.Name),
		MetricType:     req.MetricType,
		Operator:       req.Operator,
		Threshold:      req.Threshold,
		ServiceName:    serviceName,
		Enabled:        enabled,
	})
}

func (s *AlertRuleService) Update(ctx context.Context, organizationID, id string, req models.UpdateAlertRuleRequest) (models.AlertRule, error) {
	existing, err := s.pg.GetAlertRuleByID(ctx, organizationID, id)
	if err != nil {
		return models.AlertRule{}, err
	}

	if err := req.Validate(existing); err != nil {
		return models.AlertRule{}, err
	}

	updated := existing
	if req.Name != nil {
		updated.Name = strings.TrimSpace(*req.Name)
	}
	if req.MetricType != nil {
		updated.MetricType = *req.MetricType
	}
	if req.Operator != nil {
		updated.Operator = *req.Operator
	}
	if req.Threshold != nil {
		updated.Threshold = *req.Threshold
	}
	if req.ServiceName != nil {
		trimmed := strings.TrimSpace(*req.ServiceName)
		if trimmed == "" {
			updated.ServiceName = nil
		} else {
			updated.ServiceName = &trimmed
		}
	}
	if req.Enabled != nil {
		updated.Enabled = *req.Enabled
	}

	return s.pg.UpdateAlertRule(ctx, updated)
}

func (s *AlertRuleService) Delete(ctx context.Context, organizationID, id string) error {
	return s.pg.DeleteAlertRule(ctx, organizationID, id)
}
