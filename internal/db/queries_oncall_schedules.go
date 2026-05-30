package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/angelsinghal/logsense/internal/models"
)

var ErrOnCallScheduleOverlap = errors.New("on-call schedule overlaps with existing schedule")
var ErrUserOutsideOrganization = errors.New("user does not belong to your organization")
var ErrOnCallAssigneeMustBeDeveloper = errors.New("on-call assignee must be a developer")

func (p *PGPool) CreateOnCallSchedule(
	ctx context.Context,
	organizationID string,
	userID string,
	startDate time.Time,
	endDate time.Time,
) (models.OnCallSchedule, error) {
	tx, err := p.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnCallSchedule{}, fmt.Errorf("begin create on-call schedule tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var ownerOrgID string
	var role string
	err = tx.QueryRow(ctx, `SELECT organization_id, role FROM users WHERE id = $1`, userID).Scan(&ownerOrgID, &role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnCallSchedule{}, ErrUserNotFound
		}
		return models.OnCallSchedule{}, fmt.Errorf("validate schedule user: %w", err)
	}
	if ownerOrgID != organizationID {
		return models.OnCallSchedule{}, ErrUserOutsideOrganization
	}
	if role != string(models.RoleDeveloper) {
		return models.OnCallSchedule{}, ErrOnCallAssigneeMustBeDeveloper
	}

	var overlaps bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM oncall_schedules s
			JOIN users u ON u.id = s.user_id
			WHERE u.organization_id = $1
			  AND s.start_date < $3
			  AND s.end_date > $2
		)
	`, organizationID, startDate.UTC(), endDate.UTC()).Scan(&overlaps)
	if err != nil {
		return models.OnCallSchedule{}, fmt.Errorf("check on-call overlap: %w", err)
	}
	if overlaps {
		return models.OnCallSchedule{}, ErrOnCallScheduleOverlap
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO oncall_schedules (id, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, start_date, end_date, created_at
	`, uuid.NewString(), userID, startDate.UTC(), endDate.UTC())

	var schedule models.OnCallSchedule
	if err := row.Scan(&schedule.ID, &schedule.UserID, &schedule.StartDate, &schedule.EndDate, &schedule.CreatedAt); err != nil {
		return models.OnCallSchedule{}, fmt.Errorf("insert on-call schedule: %w", err)
	}

	if err := tx.QueryRow(ctx, `SELECT name, email FROM users WHERE id = $1`, schedule.UserID).
		Scan(&schedule.UserName, &schedule.UserEmail); err != nil {
		return models.OnCallSchedule{}, fmt.Errorf("load on-call user details: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnCallSchedule{}, fmt.Errorf("commit on-call schedule tx: %w", err)
	}
	return schedule, nil
}

func (p *PGPool) ListOnCallSchedules(ctx context.Context, organizationID string) ([]models.OnCallSchedule, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT s.id, s.user_id, u.name, u.email, s.start_date, s.end_date, s.created_at
		FROM oncall_schedules s
		JOIN users u ON u.id = s.user_id
		WHERE u.organization_id = $1
		ORDER BY s.start_date DESC
	`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list on-call schedules: %w", err)
	}
	defer rows.Close()

	var schedules []models.OnCallSchedule
	for rows.Next() {
		var s models.OnCallSchedule
		if err := rows.Scan(
			&s.ID,
			&s.UserID,
			&s.UserName,
			&s.UserEmail,
			&s.StartDate,
			&s.EndDate,
			&s.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan on-call schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}
