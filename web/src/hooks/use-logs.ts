import { useQuery } from '@tanstack/react-query'
import { fetchLogAnalytics, searchLogs, type LogFilterParams, type LogSearchParams } from '@/services/api/logs'

type QueryOptions = {
  enabled?: boolean
  refetchInterval?: number | false
}

export function useLogSearch(params: LogSearchParams, options: QueryOptions = {}) {
  return useQuery({
    queryKey: ['logs-search', params],
    queryFn: () => searchLogs(params),
    enabled: options.enabled ?? true,
    refetchInterval: options.refetchInterval,
    placeholderData: (previous) => previous,
  })
}

export function useLogAnalytics(params: LogFilterParams, options: QueryOptions = {}) {
  return useQuery({
    queryKey: ['logs-analytics', params],
    queryFn: () => fetchLogAnalytics(params),
    enabled: options.enabled ?? true,
    refetchInterval: options.refetchInterval,
    placeholderData: (previous) => previous,
  })
}
