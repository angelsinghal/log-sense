import { apiClient } from '@/services/api/client'
import type {
  LogAnalyticsResult,
  LogEvent,
  LogFilterParams,
  LogSearchResult,
} from '@/services/api/types'

export interface LogSearchParams extends LogFilterParams {
  page?: number
  page_size?: number
}

export async function searchLogs(params: LogSearchParams = {}) {
  const { data } = await apiClient.get<LogSearchResult>('/api/v1/logs/search', { params })
  return data
}

export async function fetchLogAnalytics(params: LogFilterParams = {}) {
  const { data } = await apiClient.get<LogAnalyticsResult>('/api/v1/logs/analytics', { params })
  return data
}

export type { LogEvent, LogSearchResult, LogAnalyticsResult, LogFilterParams }
