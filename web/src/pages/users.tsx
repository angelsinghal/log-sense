import { useState } from 'react'
import { UserPlus } from 'lucide-react'
import { CreateUserDialog } from '@/components/create-user-dialog'
import { PageHeader } from '@/components/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '@/hooks/use-auth'
import { useUsers } from '@/hooks/use-users'
import { formatDate } from '@/lib/utils'
import { getApiErrorMessage } from '@/services/api/client'

export function UsersPage() {
  const { user: currentUser } = useAuth()
  const usersQuery = useUsers()
  const [createOpen, setCreateOpen] = useState(false)

  return (
    <div className="space-y-8">
      <PageHeader
        title="Users"
        description="Manage developer accounts in your organization."
        actions={
          <Button onClick={() => setCreateOpen(true)}>
            <UserPlus className="h-4 w-4" />
            Add developer
          </Button>
        }
      />

      <Card>
        <CardHeader>
          <CardTitle>Team members</CardTitle>
          <CardDescription>
            {usersQuery.data?.length ?? 0} user{usersQuery.data?.length === 1 ? '' : 's'} in{' '}
            {currentUser?.organization_name ?? 'your organization'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {usersQuery.isLoading ? (
            <div className="space-y-2">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : usersQuery.isError ? (
            <p className="text-sm text-destructive">{getApiErrorMessage(usersQuery.error)}</p>
          ) : usersQuery.data?.length === 0 ? (
            <p className="text-sm text-muted-foreground">No users yet. Create a developer to get started.</p>
          ) : (
            <div className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b bg-muted/40 text-left">
                    <th className="px-4 py-3 font-medium">Name</th>
                    <th className="px-4 py-3 font-medium">Email</th>
                    <th className="px-4 py-3 font-medium">Role</th>
                    <th className="px-4 py-3 font-medium">Created</th>
                  </tr>
                </thead>
                <tbody>
                  {usersQuery.data?.map((member) => (
                    <tr key={member.id} className="border-b last:border-0">
                      <td className="px-4 py-3 font-medium">
                        {member.name}
                        {currentUser?.id === member.id ? (
                          <span className="ml-2 text-xs font-normal text-muted-foreground">(you)</span>
                        ) : null}
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">{member.email}</td>
                      <td className="px-4 py-3">
                        <Badge variant={member.role === 'admin' ? 'default' : 'secondary'} className="capitalize">
                          {member.role}
                        </Badge>
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">{formatDate(member.created_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      <CreateUserDialog open={createOpen} onOpenChange={setCreateOpen} />
    </div>
  )
}
