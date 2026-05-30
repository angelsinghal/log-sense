export type IncidentStatus = 'open' | 'resolved'

export type UserRole = 'admin' | 'developer'

export interface Incident {
  id: string
  service_name: string
  incident_type: string
  status: IncidentStatus
  title: string
  raw_context: Record<string, unknown>
  ai_summary?: string | null
  created_at: string
  resolved_at?: string | null
}

export interface LogMetric {
  id: number
  service_name: string
  window_start: string
  window_end: string
  request_count: number
  error_count: number
  p95_latency_ms: number
  error_rate: number
  created_at: string
}

export interface HealthResponse {
  status: string
  postgres: string
  redis: string
  opensearch?: string
}

export interface IngestLogPayload {
  service_name: string
  level: 'info' | 'warn' | 'error'
  message?: string
  latency_ms?: number
  status_code?: number
}

export interface LoginRequest {
  email: string
  password: string
}

export interface UserProfile {
  id: string
  email: string
  name: string
  role: UserRole
  organization_id: string
  organization_name: string
}

/** @deprecated Use UserProfile */
export type AuthUser = UserProfile

export type MetricType = 'error_rate' | 'p95_latency'

export type AlertOperator = 'gt' | 'gte' | 'lt' | 'lte' | 'eq'

export interface AlertRule {
  id: string
  name: string
  metric_type: MetricType
  operator: AlertOperator
  threshold: number
  service_name?: string | null
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface CreateAlertRulePayload {
  name: string
  metric_type: MetricType
  operator: AlertOperator
  threshold: number
  service_name?: string
  enabled?: boolean
}

export interface UpdateAlertRulePayload {
  name?: string
  metric_type?: MetricType
  operator?: AlertOperator
  threshold?: number
  service_name?: string
  enabled?: boolean
}

export interface OnCallSchedule {
  id: string
  user_id: string
  user_name: string
  user_email: string
  start_date: string
  end_date: string
  created_at: string
}

export interface CreateOnCallSchedulePayload {
  user_id: string
  start_date: string
  end_date: string
}

export type LogLevel = 'info' | 'warn' | 'error'

export interface LogEvent {
  id: string
  service_name: string
  level: LogLevel
  message: string
  latency_ms: number
  status_code: number
  timestamp: string
}

export interface LogSearchResult {
  items: LogEvent[]
  total: number
  page: number
  page_size: number
}

export interface LogVolumeBucket {
  timestamp: string
  count: number
}

export interface LogLevelBucket {
  level: string
  count: number
}

export interface LogAnalyticsResult {
  volume: LogVolumeBucket[]
  level_counts: LogLevelBucket[]
  total: number
  interval: string
}

export interface LogFilterParams {
  service_name?: string
  level?: string
  status_code?: number
  from?: string
  to?: string
  q?: string
}

export interface ObservabilityFilterParams {
  service_name?: string
  from?: string
  to?: string
}

export interface ObservabilitySummary {
  open_incidents: number
  total_requests: number
  avg_error_rate: number
  latest_p95_latency_ms: number
}

export interface MetricTimePoint {
  timestamp: string
  request_count: number
  error_rate: number
  p95_latency_ms: number
}

export interface IncidentTrendPoint {
  timestamp: string
  created: number
  resolved: number
}

export interface ObservabilityDashboard {
  services: string[]
  summary: ObservabilitySummary
  metrics: MetricTimePoint[]
  incidents: IncidentTrendPoint[]
}
