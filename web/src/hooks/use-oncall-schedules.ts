import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createOnCallSchedule, fetchOnCallSchedules } from '@/services/api/oncall-schedules'
import type { CreateOnCallSchedulePayload } from '@/services/api/types'

export function useOnCallSchedules() {
  return useQuery({
    queryKey: ['oncall-schedules'],
    queryFn: fetchOnCallSchedules,
  })
}

export function useCreateOnCallSchedule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CreateOnCallSchedulePayload) => createOnCallSchedule(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['oncall-schedules'] })
    },
  })
}
