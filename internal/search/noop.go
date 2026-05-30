package search

import (
	"context"

	"github.com/angelsinghal/logsense/internal/models"
)

type Noop struct{}

func NewNoop() *Noop {
	return &Noop{}
}

func (n *Noop) Enabled() bool { return false }

func (n *Noop) Ping(ctx context.Context) error { return ErrUnavailable }

func (n *Noop) EnsureIndex(ctx context.Context) error { return nil }

func (n *Noop) IndexEvents(ctx context.Context, events []models.LogEvent) error {
	return nil
}

func (n *Noop) Search(ctx context.Context, query LogSearchQuery) (LogSearchResult, error) {
	return LogSearchResult{}, ErrUnavailable
}

func (n *Noop) Analytics(ctx context.Context, filter LogFilterQuery) (LogAnalyticsResult, error) {
	return LogAnalyticsResult{}, ErrUnavailable
}
