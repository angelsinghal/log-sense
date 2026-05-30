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

var ErrNoActiveOnCallEngineer = errors.New("no active on-call engineer")

func (p *PGPool) EnqueueIncidentNotification(ctx context.Context, incidentID string) error {
	_, err := p.Pool.Exec(ctx, `
		INSERT INTO notifications (id, incident_id, status, attempts, max_attempts, next_attempt_at)
		VALUES ($1, $2, 'queued', 0, 5, NOW())
		ON CONFLICT (incident_id) DO NOTHING
	`, uuid.NewString(), incidentID)
	if err != nil {
		return fmt.Errorf("enqueue incident notification: %w", err)
	}
	return nil
}

func (p *PGPool) ClaimPendingNotifications(ctx context.Context, limit int) ([]models.Notification, error) {
	if limit <= 0 {
		limit = 20
	}

	tx, err := p.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin claim notifications tx: %w", err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		WITH candidates AS (
			SELECT id
			FROM notifications
			WHERE status IN ('queued', 'retrying')
			  AND next_attempt_at <= NOW()
			ORDER BY next_attempt_at ASC
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE notifications n
		SET status = 'processing',
		    updated_at = NOW()
		FROM candidates c
		WHERE n.id = c.id
		RETURNING n.id, n.incident_id, n.status, n.attempts, n.max_attempts,
		          n.last_error, n.next_attempt_at, n.sent_at, n.created_at, n.updated_at
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("claim notifications query: %w", err)
	}
	defer rows.Close()

	notifications, err := scanNotifications(rows)
	if err != nil {
		return nil, fmt.Errorf("scan claimed notifications: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit claim notifications tx: %w", err)
	}
	return notifications, nil
}

func (p *PGPool) MarkNotificationSent(ctx context.Context, notificationID string) error {
	tag, err := p.Pool.Exec(ctx, `
		UPDATE notifications
		SET status = 'sent', sent_at = NOW(), updated_at = NOW(), last_error = NULL
		WHERE id = $1
	`, notificationID)
	if err != nil {
		return fmt.Errorf("mark notification sent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("mark notification sent: notification not found")
	}
	return nil
}

func (p *PGPool) MarkNotificationRetry(ctx context.Context, notificationID string, attempts int, nextAttempt time.Time, lastError string) error {
	tag, err := p.Pool.Exec(ctx, `
		UPDATE notifications
		SET status = 'retrying',
		    attempts = $2,
		    next_attempt_at = $3,
		    last_error = $4,
		    updated_at = NOW()
		WHERE id = $1
	`, notificationID, attempts, nextAttempt.UTC(), lastError)
	if err != nil {
		return fmt.Errorf("mark notification retry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("mark notification retry: notification not found")
	}
	return nil
}

func (p *PGPool) MarkNotificationFailed(ctx context.Context, notificationID string, attempts int, lastError string) error {
	tag, err := p.Pool.Exec(ctx, `
		UPDATE notifications
		SET status = 'failed',
		    attempts = $2,
		    last_error = $3,
		    updated_at = NOW()
		WHERE id = $1
	`, notificationID, attempts, lastError)
	if err != nil {
		return fmt.Errorf("mark notification failed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("mark notification failed: notification not found")
	}
	return nil
}

func (p *PGPool) GetActiveOnCallEngineer(ctx context.Context, organizationID string, at time.Time) (models.OnCallEngineer, error) {
	var engineer models.OnCallEngineer
	err := p.Pool.QueryRow(ctx, `
		SELECT u.id, u.name, u.email
		FROM oncall_schedules s
		JOIN users u ON u.id = s.user_id
		WHERE u.organization_id = $1
		  AND s.start_date <= $2
		  AND s.end_date > $2
		ORDER BY s.start_date DESC
		LIMIT 1
	`, organizationID, at.UTC()).Scan(&engineer.UserID, &engineer.Name, &engineer.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnCallEngineer{}, ErrNoActiveOnCallEngineer
		}
		return models.OnCallEngineer{}, fmt.Errorf("get active on-call engineer: %w", err)
	}
	return engineer, nil
}

func scanNotifications(rows pgx.Rows) ([]models.Notification, error) {
	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		var status string
		if err := rows.Scan(
			&n.ID,
			&n.IncidentID,
			&status,
			&n.Attempts,
			&n.MaxAttempts,
			&n.LastError,
			&n.NextAttemptAt,
			&n.SentAt,
			&n.CreatedAt,
			&n.UpdatedAt,
		); err != nil {
			return nil, err
		}
		n.Status = models.NotificationStatus(status)
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}
