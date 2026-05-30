import { apiClient } from '@/services/api/client'
import type { LoginRequest, UserProfile } from '@/services/api/types'

export async function login(request: LoginRequest): Promise<UserProfile> {
  const { data } = await apiClient.post<UserProfile>('/auth/login', request)
  return data
}

export async function logout(): Promise<void> {
  await apiClient.post('/auth/logout')
}

export async function fetchMe(): Promise<UserProfile> {
  const { data } = await apiClient.get<UserProfile>('/auth/me')
  return data
}

export async function registerAdmin(payload: {
  organization_name: string
  email: string
  password: string
  name: string
}): Promise<UserProfile> {
  const { data } = await apiClient.post<UserProfile>('/auth/register-admin', payload)
  return data
}
