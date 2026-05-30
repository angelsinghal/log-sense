import { useQuery } from '@tanstack/react-query'
import { fetchObservabilityDashboard, type ObservabilityFilterParams } from '@/services/api/observability'

const STALE_TIME_MS = 30_000

export function useObservabilityDashboard(params: ObservabilityFilterParams, enabled = true) {
  return useQuery({
    queryKey: ['observability-dashboard', params],
    queryFn: () => fetchObservabilityDashboard(params),
    enabled,
    staleTime: STALE_TIME_MS,
    placeholderData: (previous) => previous,
  })
}
