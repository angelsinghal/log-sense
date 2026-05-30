package worker

import (
	"testing"

	"github.com/angelsinghal/logsense/internal/models"
)

func TestEvaluateRule(t *testing.T) {
	paymentService := "payments-api"

	tests := []struct {
		name   string
		rule   models.AlertRule
		metric models.LogMetric
		want   bool
	}{
		{
			name: "error_rate above threshold",
			rule: models.AlertRule{
				MetricType: models.MetricTypeErrorRate,
				Operator:   models.OperatorGT,
				Threshold:  0.05,
				Enabled:    true,
			},
			metric: models.LogMetric{ServiceName: "api", ErrorRate: 0.06},
			want:   true,
		},
		{
			name: "error_rate below threshold",
			rule: models.AlertRule{
				MetricType: models.MetricTypeErrorRate,
				Operator:   models.OperatorGT,
				Threshold:  0.05,
				Enabled:    true,
			},
			metric: models.LogMetric{ServiceName: "api", ErrorRate: 0.04},
			want:   false,
		},
		{
			name: "p95_latency above threshold",
			rule: models.AlertRule{
				MetricType: models.MetricTypeP95Latency,
				Operator:   models.OperatorGT,
				Threshold:  1000,
				Enabled:    true,
			},
			metric: models.LogMetric{ServiceName: "api", P95LatencyMs: 1200},
			want:   true,
		},
		{
			name: "service scoped rule skips other services",
			rule: models.AlertRule{
				MetricType:  models.MetricTypeErrorRate,
				Operator:    models.OperatorGT,
				Threshold:   0.05,
				ServiceName: &paymentService,
				Enabled:     true,
			},
			metric: models.LogMetric{ServiceName: "api", ErrorRate: 0.9},
			want:   false,
		},
		{
			name: "disabled rule",
			rule: models.AlertRule{
				MetricType: models.MetricTypeErrorRate,
				Operator:   models.OperatorGT,
				Threshold:  0.05,
				Enabled:    false,
			},
			metric: models.LogMetric{ServiceName: "api", ErrorRate: 0.9},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evaluateRule(tt.rule, tt.metric); got != tt.want {
				t.Fatalf("evaluateRule() = %v, want %v", got, tt.want)
			}
		})
	}
}
