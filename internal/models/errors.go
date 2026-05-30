package models

import "errors"

var (
	ErrInvalidMetricType = errors.New("metric_type must be error_rate or p95_latency")
	ErrInvalidOperator   = errors.New("operator must be gt, gte, lt, lte, or eq")
	ErrInvalidThreshold  = errors.New("threshold out of valid range for metric type")
	ErrInvalidDateRange  = errors.New("end_date must be after start_date")
)
