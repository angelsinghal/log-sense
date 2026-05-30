import { apiClient } from '@/services/api/client'
import type { CreateOnCallSchedulePayload, OnCallSchedule } from '@/services/api/types'

export async function fetchOnCallSchedules() {
  const { data } = await apiClient.get<OnCallSchedule[]>('/api/v1/oncall-schedules')
  return data
}

export async function createOnCallSchedule(payload: CreateOnCallSchedulePayload) {
  const { data } = await apiClient.post<OnCallSchedule>('/api/v1/oncall-schedules', payload)
  return data
}
