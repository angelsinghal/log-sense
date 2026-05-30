package search

import (
	"context"
	"errors"
	"time"

	"github.com/angelsinghal/logsense/internal/models"
)

var ErrUnavailable = errors.New("log search is not configured")

// LogSearcher indexes and queries log events in OpenSearch.
// PostgreSQL remains the source of truth; this is search/analytics only.
type LogSearcher interface {
	Enabled() bool
	Ping(ctx context.Context) error
	EnsureIndex(ctx context.Context) error
	IndexEvents(ctx context.Context, events []models.LogEvent) error
	Search(ctx context.Context, query LogSearchQuery) (LogSearchResult, error)
	Analytics(ctx context.Context, filter LogFilterQuery) (LogAnalyticsResult, error)
}

// LogFilterQuery holds shared search/analytics filters (no pagination).
type LogFilterQuery struct {
	OrganizationID string
	ServiceName string
	Level       string
	StatusCode  *int
	From        *time.Time
	To          *time.Time
	Query       string
}

type LogAnalyticsResult struct {
	Volume      []VolumeBucket `json:"volume"`
	LevelCounts []LevelBucket  `json:"level_counts"`
	Total       int64          `json:"total"`
	Interval    string         `json:"interval"`
}

type VolumeBucket struct {
	Timestamp time.Time `json:"timestamp"`
	Count     int64     `json:"count"`
}

type LevelBucket struct {
	Level string `json:"level"`
	Count int64 `json:"count"`
}

type LogSearchQuery struct {
	LogFilterQuery
	Page     int
	PageSize int
}

type LogSearchResult struct {
	Items    []models.LogEvent `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

func (q *LogSearchQuery) Normalize() {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}
}

func (q LogSearchQuery) Offset() int {
	return (q.Page - 1) * q.PageSize
}
