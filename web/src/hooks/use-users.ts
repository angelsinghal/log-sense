import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createDeveloper, fetchUsers, type CreateDeveloperPayload } from '@/services/api/users'

export function useUsers(enabled = true) {
  return useQuery({
    queryKey: ['users'],
    queryFn: fetchUsers,
    enabled,
  })
}

export function useCreateDeveloper() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CreateDeveloperPayload) => createDeveloper(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['users'] })
    },
  })
}
