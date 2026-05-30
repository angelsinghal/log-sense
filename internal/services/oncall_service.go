package services

import (
	"context"

	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
)

type OnCallService struct {
	pg *db.PGPool
}

func NewOnCallService(pg *db.PGPool) *OnCallService {
	return &OnCallService{pg: pg}
}

func (s *OnCallService) CreateSchedule(
	ctx context.Context,
	organizationID string,
	req models.CreateOnCallScheduleRequest,
) (models.OnCallSchedule, error) {
	if err := req.Validate(); err != nil {
		return models.OnCallSchedule{}, err
	}
	if !req.EndDate.After(req.StartDate) {
		return models.OnCallSchedule{}, models.ErrInvalidDateRange
	}

	return s.pg.CreateOnCallSchedule(ctx, organizationID, req.UserID, req.StartDate, req.EndDate)
}

func (s *OnCallService) ListSchedules(ctx context.Context, organizationID string) ([]models.OnCallSchedule, error) {
	return s.pg.ListOnCallSchedules(ctx, organizationID)
}
