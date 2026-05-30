import { apiClient } from '@/services/api/client'
import type { Incident } from '@/services/api/types'

export async function fetchIncidents() {
  const { data } = await apiClient.get<Incident[]>('/api/v1/incidents')
  return data
}

export async function fetchIncident(id: string) {
  const { data } = await apiClient.get<Incident>(`/api/v1/incidents/${id}`)
  return data
}

export async function resolveIncident(id: string) {
  const { data } = await apiClient.post<Incident>(`/api/v1/incidents/${id}/resolve`)
  return data
}
