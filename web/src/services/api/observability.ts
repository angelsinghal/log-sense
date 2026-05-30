import { apiClient } from '@/services/api/client'
import type { ObservabilityDashboard, ObservabilityFilterParams } from '@/services/api/types'

export async function fetchObservabilityDashboard(params: ObservabilityFilterParams = {}) {
  const { data } = await apiClient.get<ObservabilityDashboard>('/api/v1/observability/dashboard', {
    params,
  })
  return data
}

export type { ObservabilityDashboard, ObservabilityFilterParams }
