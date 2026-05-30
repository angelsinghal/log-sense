import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { fetchIncident, fetchIncidents, resolveIncident } from '@/services/api/incidents'

export function useIncidents() {
  return useQuery({
    queryKey: ['incidents'],
    queryFn: fetchIncidents,
  })
}

export function useIncident(id: string | null) {
  return useQuery({
    queryKey: ['incident', id],
    queryFn: () => fetchIncident(id!),
    enabled: Boolean(id),
  })
}

export function useResolveIncident() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: resolveIncident,
    onSuccess: async (_data, id) => {
      await queryClient.invalidateQueries({ queryKey: ['incidents'] })
      await queryClient.invalidateQueries({ queryKey: ['incident', id] })
    },
  })
}
