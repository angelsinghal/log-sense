import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Loader2 } from 'lucide-react'
import { PageHeader } from '@/components/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate } from '@/lib/utils'
import { getApiErrorMessage } from '@/services/api/client'
import { toastError, toastSuccess } from '@/lib/toast'
import { useAuth } from '@/hooks/use-auth'
import { fetchIncident, fetchIncidents, resolveIncident } from '@/services/api/incidents'

export function IncidentsPage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const queryClient = useQueryClient()
  const [selectedId, setSelectedId] = useState<string | null>(null)

  const incidentsQuery = useQuery({ queryKey: ['incidents'], queryFn: fetchIncidents })
  const detailQuery = useQuery({
    queryKey: ['incident', selectedId],
    queryFn: () => fetchIncident(selectedId!),
    enabled: Boolean(selectedId),
  })

  const resolveMutation = useMutation({
    mutationFn: resolveIncident,
    onSuccess: async () => {
      toastSuccess('Incident resolved')
      await queryClient.invalidateQueries({ queryKey: ['incidents'] })
      if (selectedId) {
        await queryClient.invalidateQueries({ queryKey: ['incident', selectedId] })
      }
    },
    onError: (error) => {
      toastError(getApiErrorMessage(error, 'Failed to resolve incident'))
    },
  })

  return (
    <div className="space-y-8">
      <PageHeader
        title="Incidents"
        description="Anomalies detected by the worker with AI-generated summaries."
      />

      <div className="grid gap-6 lg:grid-cols-5">
        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle>All incidents</CardTitle>
            <CardDescription>{incidentsQuery.data?.length ?? 0} total</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {incidentsQuery.isLoading ? (
              <Skeleton className="h-24 w-full" />
            ) : incidentsQuery.isError ? (
              <p className="text-sm text-destructive">{getApiErrorMessage(incidentsQuery.error)}</p>
            ) : (
              incidentsQuery.data?.map((incident) => (
                <button
                  key={incident.id}
                  type="button"
                  onClick={() => setSelectedId(incident.id)}
                  className={`w-full rounded-lg border p-3 text-left transition-colors hover:bg-accent ${
                    selectedId === incident.id ? 'border-primary bg-accent/50' : ''
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <p className="font-medium text-sm">{incident.title}</p>
                    <Badge variant={incident.status === 'open' ? 'destructive' : 'success'}>
                      {incident.status}
                    </Badge>
                  </div>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {incident.incident_type} · {incident.service_name}
                  </p>
                </button>
              ))
            )}
          </CardContent>
        </Card>

        <Card className="lg:col-span-3">
          <CardHeader className="flex flex-row items-center justify-between">
            <div>
              <CardTitle>Incident detail</CardTitle>
              <CardDescription>Select an incident to view context and summary.</CardDescription>
            </div>
            {isAdmin && detailQuery.data?.status === 'open' ? (
              <Button
                size="sm"
                disabled={resolveMutation.isPending}
                onClick={() => selectedId && resolveMutation.mutate(selectedId)}
              >
                {resolveMutation.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
                Resolve
              </Button>
            ) : null}
          </CardHeader>
          <CardContent className="space-y-4">
            {!selectedId ? (
              <p className="text-sm text-muted-foreground">No incident selected.</p>
            ) : detailQuery.isLoading ? (
              <Skeleton className="h-40 w-full" />
            ) : detailQuery.isError ? (
              <p className="text-sm text-destructive">{getApiErrorMessage(detailQuery.error)}</p>
            ) : detailQuery.data ? (
              <>
                <div>
                  <p className="text-lg font-semibold">{detailQuery.data.title}</p>
                  <p className="text-sm text-muted-foreground">
                    {detailQuery.data.service_name} · {formatDate(detailQuery.data.created_at)}
                  </p>
                </div>
                {detailQuery.data.ai_summary ? (
                  <div className="rounded-lg border bg-muted/40 p-4">
                    <p className="mb-2 text-xs font-medium uppercase text-muted-foreground">AI summary</p>
                    <p className="text-sm leading-relaxed">{detailQuery.data.ai_summary}</p>
                  </div>
                ) : (
                  <p className="text-sm text-muted-foreground">AI summary pending…</p>
                )}
                <div>
                  <p className="mb-2 text-xs font-medium uppercase text-muted-foreground">Raw context</p>
                  <pre className="max-h-64 overflow-auto rounded-lg border bg-muted/30 p-3 text-xs">
                    {JSON.stringify(detailQuery.data.raw_context, null, 2)}
                  </pre>
                </div>
              </>
            ) : null}
            {resolveMutation.isError ? (
              <p className="text-sm text-destructive">{getApiErrorMessage(resolveMutation.error)}</p>
            ) : null}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
