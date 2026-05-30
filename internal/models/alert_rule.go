package models

import "time"

type MetricType string

const (
	MetricTypeErrorRate  MetricType = "error_rate"
	MetricTypeP95Latency MetricType = "p95_latency"
)

func (m MetricType) Valid() bool {
	return m == MetricTypeErrorRate || m == MetricTypeP95Latency
}

type AlertOperator string

const (
	OperatorGT  AlertOperator = "gt"
	OperatorGTE AlertOperator = "gte"
	OperatorLT  AlertOperator = "lt"
	OperatorLTE AlertOperator = "lte"
	OperatorEQ  AlertOperator = "eq"
)

func (o AlertOperator) Valid() bool {
	switch o {
	case OperatorGT, OperatorGTE, OperatorLT, OperatorLTE, OperatorEQ:
		return true
	default:
		return false
	}
}

type AlertRule struct {
	ID          string        `json:"id"`
	OrganizationID string     `json:"-"`
	Name        string        `json:"name"`
	MetricType  MetricType    `json:"metric_type"`
	Operator    AlertOperator `json:"operator"`
	Threshold   float64       `json:"threshold"`
	ServiceName *string       `json:"service_name,omitempty"`
	Enabled     bool          `json:"enabled"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type CreateAlertRuleRequest struct {
	Name        string        `json:"name" binding:"required,min=1,max=255"`
	MetricType  MetricType    `json:"metric_type" binding:"required"`
	Operator    AlertOperator `json:"operator" binding:"required"`
	Threshold   float64       `json:"threshold" binding:"required"`
	ServiceName *string       `json:"service_name"`
	Enabled     *bool         `json:"enabled"`
}

type UpdateAlertRuleRequest struct {
	Name        *string        `json:"name"`
	MetricType  *MetricType    `json:"metric_type"`
	Operator    *AlertOperator `json:"operator"`
	Threshold   *float64       `json:"threshold"`
	ServiceName *string        `json:"service_name"`
	Enabled     *bool          `json:"enabled"`
}

func (r *CreateAlertRuleRequest) Validate() error {
	if !r.MetricType.Valid() {
		return ErrInvalidMetricType
	}
	if !r.Operator.Valid() {
		return ErrInvalidOperator
	}
	if r.MetricType == MetricTypeErrorRate && (r.Threshold < 0 || r.Threshold > 1) {
		return ErrInvalidThreshold
	}
	if r.MetricType == MetricTypeP95Latency && r.Threshold < 0 {
		return ErrInvalidThreshold
	}
	return nil
}

func (r *UpdateAlertRuleRequest) Validate(existing AlertRule) error {
	metricType := existing.MetricType
	if r.MetricType != nil {
		if !r.MetricType.Valid() {
			return ErrInvalidMetricType
		}
		metricType = *r.MetricType
	}
	if r.Operator != nil && !r.Operator.Valid() {
		return ErrInvalidOperator
	}
	threshold := existing.Threshold
	if r.Threshold != nil {
		threshold = *r.Threshold
	}
	if metricType == MetricTypeErrorRate && (threshold < 0 || threshold > 1) {
		return ErrInvalidThreshold
	}
	if metricType == MetricTypeP95Latency && threshold < 0 {
		return ErrInvalidThreshold
	}
	return nil
}
