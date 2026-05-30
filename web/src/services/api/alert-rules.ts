import { apiClient } from '@/services/api/client'
import type {
  AlertOperator,
  AlertRule,
  CreateAlertRulePayload,
  MetricType,
  UpdateAlertRulePayload,
} from '@/services/api/types'

export async function fetchAlertRules(serviceName?: string) {
  const params = serviceName ? { service_name: serviceName } : undefined
  const { data } = await apiClient.get<AlertRule[]>('/api/v1/alert-rules', { params })
  return data
}

export async function fetchAlertRule(id: string) {
  const { data } = await apiClient.get<AlertRule>(`/api/v1/alert-rules/${id}`)
  return data
}

export async function createAlertRule(payload: CreateAlertRulePayload) {
  const { data } = await apiClient.post<AlertRule>('/api/v1/alert-rules', payload)
  return data
}

export async function updateAlertRule(id: string, payload: UpdateAlertRulePayload) {
  const { data } = await apiClient.put<AlertRule>(`/api/v1/alert-rules/${id}`, payload)
  return data
}

export async function deleteAlertRule(id: string) {
  await apiClient.delete(`/api/v1/alert-rules/${id}`)
}

export function formatOperator(op: AlertOperator): string {
  const map: Record<AlertOperator, string> = {
    gt: '>',
    gte: '>=',
    lt: '<',
    lte: '<=',
    eq: '=',
  }
  return map[op]
}

export function formatMetricType(metric: MetricType): string {
  return metric === 'error_rate' ? 'error_rate' : 'p95_latency'
}

export function formatThreshold(metric: MetricType, threshold: number): string {
  if (metric === 'error_rate') {
    return String(threshold)
  }
  return String(threshold)
}

export function formatRuleCondition(rule: Pick<AlertRule, 'metric_type' | 'operator' | 'threshold'>): string {
  return `${formatMetricType(rule.metric_type)} ${formatOperator(rule.operator)} ${formatThreshold(rule.metric_type, rule.threshold)}`
}
