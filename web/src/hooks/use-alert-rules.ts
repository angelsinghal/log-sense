import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  createAlertRule,
  deleteAlertRule,
  fetchAlertRules,
  updateAlertRule,
} from '@/services/api/alert-rules'
import type { CreateAlertRulePayload, UpdateAlertRulePayload } from '@/services/api/types'

export function useAlertRules(serviceName?: string) {
  return useQuery({
    queryKey: ['alert-rules', serviceName ?? ''],
    queryFn: () => fetchAlertRules(serviceName),
  })
}

export function useCreateAlertRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CreateAlertRulePayload) => createAlertRule(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['alert-rules'] })
    },
  })
}

export function useUpdateAlertRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpdateAlertRulePayload }) =>
      updateAlertRule(id, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['alert-rules'] })
    },
  })
}

export function useDeleteAlertRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => deleteAlertRule(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['alert-rules'] })
    },
  })
}
