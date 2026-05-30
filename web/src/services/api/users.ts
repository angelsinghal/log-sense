import { apiClient } from '@/services/api/client'
import type { UserProfile, UserRole } from '@/services/api/types'

export interface TeamUser {
  id: string
  name: string
  email: string
  role: UserRole
  created_at: string
}

export interface CreateDeveloperPayload {
  name: string
  email: string
  password: string
}

export async function fetchUsers() {
  const { data } = await apiClient.get<TeamUser[]>('/users')
  return data
}

export async function createDeveloper(payload: CreateDeveloperPayload) {
  const { data } = await apiClient.post<TeamUser>('/users', payload)
  return data
}

export type { UserProfile }
