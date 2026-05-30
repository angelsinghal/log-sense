package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/notify"
)

const (
	defaultNotificationPollInterval = 10 * time.Second
	defaultNotificationBatchSize    = 20
	maxRetryDelay                   = 15 * time.Minute
	baseRetryDelay                  = 30 * time.Second
)

type NotificationWorker struct {
	pg        *db.PGPool
	sender    notify.Sender
	interval  time.Duration
	batchSize int
	logger    *slog.Logger
}

func NewNotificationWorker(pg *db.PGPool, sender notify.Sender, interval time.Duration, logger *slog.Logger) *NotificationWorker {
	if interval <= 0 {
		interval = defaultNotificationPollInterval
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &NotificationWorker{
		pg:        pg,
		sender:    sender,
		interval:  interval,
		batchSize: defaultNotificationBatchSize,
		logger:    logger,
	}
}

func (w *NotificationWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.logger.Info("notification worker started", "interval", w.interval.String(), "batch_size", w.batchSize)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("notification worker stopped")
			return
		case <-ticker.C:
			RunWithRecovery(w.logger, "notification_worker", func() {
				w.runCycle(ctx)
			})
		}
	}
}

func (w *NotificationWorker) runCycle(ctx context.Context) {
	notifications, err := w.pg.ClaimPendingNotifications(ctx, w.batchSize)
	if err != nil {
		w.logger.Error("claim pending notifications failed", "error", err)
		return
	}
	if len(notifications) == 0 {
		return
	}

	for _, job := range notifications {
		w.processNotification(ctx, job)
	}

	w.logger.Info("notification worker cycle complete", "processed", len(notifications))
}

func (w *NotificationWorker) processNotification(ctx context.Context, job models.Notification) {
	log := w.logger.With("notification_id", job.ID, "incident_id", job.IncidentID, "attempts", job.Attempts)

	incident, err := w.pg.GetIncidentByIDUnscoped(ctx, job.IncidentID)
	if err != nil {
		w.failOrRetry(ctx, job, fmt.Errorf("load incident: %w", err), log)
		return
	}

	engineer, err := w.pg.GetActiveOnCallEngineer(ctx, incident.OrganizationID, time.Now().UTC())
	if err != nil {
		w.failOrRetry(ctx, job, fmt.Errorf("resolve active on-call engineer: %w", err), log)
		return
	}

	if err := w.sender.SendIncidentNotification(ctx, *incident, engineer); err != nil {
		w.failOrRetry(ctx, job, fmt.Errorf("send notification email: %w", err), log)
		return
	}

	if err := w.pg.MarkNotificationSent(ctx, job.ID); err != nil {
		log.Error("mark notification sent failed", "error", err)
		return
	}

	log.Info("incident notification sent", "recipient_email", engineer.Email)
}

func (w *NotificationWorker) failOrRetry(ctx context.Context, job models.Notification, processErr error, log *slog.Logger) {
	attempts := job.Attempts + 1
	lastError := processErr.Error()

	if attempts >= job.MaxAttempts {
		if err := w.pg.MarkNotificationFailed(ctx, job.ID, attempts, lastError); err != nil {
			log.Error("mark notification failed status failed", "error", err, "process_error", processErr)
			return
		}
		log.Error("notification marked failed after max retries", "error", processErr, "final_attempts", attempts)
		return
	}

	nextAttempt := time.Now().UTC().Add(retryDelay(attempts))
	if err := w.pg.MarkNotificationRetry(ctx, job.ID, attempts, nextAttempt, lastError); err != nil {
		log.Error("mark notification retry failed", "error", err, "process_error", processErr)
		return
	}

	log.Warn("notification retry scheduled",
		"error", processErr,
		"attempts", attempts,
		"next_attempt_at", nextAttempt.Format(time.RFC3339),
	)
}

func retryDelay(attempts int) time.Duration {
	if attempts <= 1 {
		return baseRetryDelay
	}

	delay := baseRetryDelay
	for i := 1; i < attempts; i++ {
		delay *= 2
		if delay >= maxRetryDelay {
			return maxRetryDelay
		}
	}
	return delay
}
