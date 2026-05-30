import { useMemo, useState } from 'react'
import { Loader2 } from 'lucide-react'
import { PageHeader } from '@/components/page-header'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '@/hooks/use-auth'
import { useOnCallSchedules, useCreateOnCallSchedule } from '@/hooks/use-oncall-schedules'
import { useUsers } from '@/hooks/use-users'
import { formatDate } from '@/lib/utils'
import { toastError, toastSuccess } from '@/lib/toast'
import { getApiErrorMessage } from '@/services/api/client'

type ViewMode = 'table' | 'calendar'

function toDateInput(date: Date): string {
  return date.toISOString().slice(0, 10)
}

function dayRange(startRaw: string, endRaw: string): string[] {
  const start = new Date(startRaw)
  const end = new Date(endRaw)
  const days: string[] = []
  const cursor = new Date(start)
  while (cursor < end) {
    days.push(cursor.toISOString().slice(0, 10))
    cursor.setDate(cursor.getDate() + 1)
  }
  return days
}

export function OnCallSchedulePage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const schedulesQuery = useOnCallSchedules()
  const usersQuery = useUsers(isAdmin)
  const createSchedule = useCreateOnCallSchedule()

  const [view, setView] = useState<ViewMode>('table')
  const [userId, setUserId] = useState('')
  const [startDate, setStartDate] = useState(toDateInput(new Date()))
  const [endDate, setEndDate] = useState(toDateInput(new Date(Date.now() + 24 * 60 * 60 * 1000)))

  const calendarRows = useMemo(() => {
    const map = new Map<string, string>()
    for (const item of schedulesQuery.data ?? []) {
      for (const d of dayRange(item.start_date, item.end_date)) {
        map.set(d, item.user_name)
      }
    }
    return [...map.entries()]
      .sort((a, b) => a[0].localeCompare(b[0]))
      .slice(0, 45)
  }, [schedulesQuery.data])

  async function handleCreate(event: React.FormEvent) {
    event.preventDefault()
    if (!userId) {
      toastError('Select an engineer')
      return
    }
    try {
      await createSchedule.mutateAsync({
        user_id: userId,
        start_date: new Date(startDate).toISOString(),
        end_date: new Date(endDate).toISOString(),
      })
      toastSuccess('On-call schedule created')
    } catch (error) {
      toastError(getApiErrorMessage(error, 'Failed to create schedule'))
    }
  }

  const developerOptions = (usersQuery.data ?? []).filter((u) => u.role === 'developer')

  return (
    <div className="space-y-8">
      <PageHeader
        title="On-call Schedule"
        description="When incidents are created, notifications are sent to the active on-call engineer only."
        actions={
          <div className="flex gap-2">
            <Button variant={view === 'table' ? 'default' : 'outline'} onClick={() => setView('table')}>
              Table
            </Button>
            <Button variant={view === 'calendar' ? 'default' : 'outline'} onClick={() => setView('calendar')}>
              Calendar
            </Button>
          </div>
        }
      />

      {isAdmin ? (
        <Card>
          <CardHeader>
            <CardTitle>Assign on-call engineer</CardTitle>
            <CardDescription>Overlapping schedules are blocked automatically.</CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreate} className="grid gap-4 md:grid-cols-4">
              <div className="space-y-2 md:col-span-2">
                <Label htmlFor="oncall-user">Engineer</Label>
                <select
                  id="oncall-user"
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
                  value={userId}
                  onChange={(e) => setUserId(e.target.value)}
                  disabled={createSchedule.isPending}
                >
                  <option value="">Select developer</option>
                  {developerOptions.map((u) => (
                    <option key={u.id} value={u.id}>
                      {u.name} ({u.email})
                    </option>
                  ))}
                </select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="oncall-start">Start date</Label>
                <Input id="oncall-start" type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} />
              </div>
              <div className="space-y-2">
                <Label htmlFor="oncall-end">End date</Label>
                <Input id="oncall-end" type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} />
              </div>
              <div className="md:col-span-4">
                <Button type="submit" disabled={createSchedule.isPending}>
                  {createSchedule.isPending ? (
                    <>
                      <Loader2 className="h-4 w-4 animate-spin" />
                      Saving...
                    </>
                  ) : (
                    'Create schedule'
                  )}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      ) : null}

      <Card>
        <CardHeader>
          <CardTitle>{view === 'table' ? 'Schedule table' : 'Schedule calendar'}</CardTitle>
          <CardDescription>
            {view === 'table'
              ? 'Assigned windows sorted by start date.'
              : 'Upcoming daily ownership (next 45 days max).'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {schedulesQuery.isLoading ? (
            <div className="space-y-2">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : schedulesQuery.isError ? (
            <p className="text-sm text-destructive">{getApiErrorMessage(schedulesQuery.error)}</p>
          ) : (schedulesQuery.data?.length ?? 0) === 0 ? (
            <p className="text-sm text-muted-foreground">No schedules configured yet.</p>
          ) : view === 'table' ? (
            <div className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b bg-muted/40 text-left">
                    <th className="px-4 py-3 font-medium">Engineer</th>
                    <th className="px-4 py-3 font-medium">Email</th>
                    <th className="px-4 py-3 font-medium">Start</th>
                    <th className="px-4 py-3 font-medium">End</th>
                  </tr>
                </thead>
                <tbody>
                  {schedulesQuery.data?.map((item) => (
                    <tr key={item.id} className="border-b last:border-0">
                      <td className="px-4 py-3 font-medium">{item.user_name}</td>
                      <td className="px-4 py-3 text-muted-foreground">{item.user_email}</td>
                      <td className="px-4 py-3 text-muted-foreground">{formatDate(item.start_date)}</td>
                      <td className="px-4 py-3 text-muted-foreground">{formatDate(item.end_date)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
              {calendarRows.map(([date, engineer]) => (
                <div key={date} className="rounded-lg border p-3">
                  <p className="text-xs text-muted-foreground">{formatDate(date)}</p>
                  <p className="font-medium">{engineer}</p>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
