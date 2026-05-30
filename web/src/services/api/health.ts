import { apiClient } from '@/services/api/client'
import type { HealthResponse } from '@/services/api/types'

export async function fetchHealth() {
  const { data } = await apiClient.get<HealthResponse>('/health')
  return data
}
