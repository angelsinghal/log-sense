package worker

import (
	"fmt"

	"github.com/angelsinghal/logsense/internal/models"
)

func ruleAppliesToService(rule models.AlertRule, serviceName string) bool {
	if rule.ServiceName == nil || *rule.ServiceName == "" {
		return true
	}
	return *rule.ServiceName == serviceName
}

func metricValue(metric models.LogMetric, metricType models.MetricType) (float64, bool) {
	switch metricType {
	case models.MetricTypeErrorRate:
		return metric.ErrorRate, true
	case models.MetricTypeP95Latency:
		return metric.P95LatencyMs, true
	default:
		return 0, false
	}
}

func evaluateOperator(value float64, op models.AlertOperator, threshold float64) bool {
	switch op {
	case models.OperatorGT:
		return value > threshold
	case models.OperatorGTE:
		return value >= threshold
	case models.OperatorLT:
		return value < threshold
	case models.OperatorLTE:
		return value <= threshold
	case models.OperatorEQ:
		return value == threshold
	default:
		return false
	}
}

func evaluateRule(rule models.AlertRule, metric models.LogMetric) bool {
	if !rule.Enabled {
		return false
	}
	if !ruleAppliesToService(rule, metric.ServiceName) {
		return false
	}

	value, ok := metricValue(metric, rule.MetricType)
	if !ok {
		return false
	}
	return evaluateOperator(value, rule.Operator, rule.Threshold)
}

func ruleIncidentType(ruleID string) string {
	return fmt.Sprintf("alert_rule:%s", ruleID)
}

func formatRuleDescription(rule models.AlertRule) string {
	service := "all services"
	if rule.ServiceName != nil && *rule.ServiceName != "" {
		service = *rule.ServiceName
	}
	return fmt.Sprintf("%s %s %s on %s", rule.MetricType, rule.Operator, formatThreshold(rule), service)
}

func formatThreshold(rule models.AlertRule) string {
	if rule.MetricType == models.MetricTypeErrorRate {
		return fmt.Sprintf("%.2f%%", rule.Threshold*100)
	}
	return fmt.Sprintf("%.0fms", rule.Threshold)
}
