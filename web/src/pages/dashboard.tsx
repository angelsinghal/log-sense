import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { AlertTriangle, CheckCircle2, Gauge, Server } from 'lucide-react'
import { ChartSkeleton } from '@/components/dashboard/chart-skeleton'
import { defaultDashboardRange } from '@/components/dashboard/chart-utils'
import { DashboardFilters, type DashboardFilterValues } from '@/components/dashboard/dashboard-filters'
import { ErrorRateChart } from '@/components/dashboard/error-rate-chart'
import { IncidentTrendChart } from '@/components/dashboard/incident-trend-chart'
import { P95LatencyChart } from '@/components/dashboard/p95-latency-chart'
import { RequestVolumeChart } from '@/components/dashboard/request-volume-chart'
import { PageHeader } from '@/components/page-header'
import { StatCard } from '@/components/stat-card'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useObservabilityDashboard } from '@/hooks/use-observability'
import { formatLatency, formatPercent } from '@/lib/utils'
import { fetchHealth } from '@/services/api/health'
import type { ObservabilityFilterParams } from '@/services/api/types'
import { getApiErrorMessage } from '@/services/api/client'

function buildApiParams(values: DashboardFilterValues): ObservabilityFilterParams {
  const params: ObservabilityFilterParams = {}
  if (values.serviceName) params.service_name = values.serviceName
  if (values.from) params.from = new Date(`${values.from}T00:00:00`).toISOString()
  if (values.to) params.to = new Date(`${values.to}T23:59:59`).toISOString()
  return params
}

export function DashboardPage() {
  const initialRange = useMemo(() => defaultDashboardRange(), [])
  const [filterValues, setFilterValues] = useState<DashboardFilterValues>({
    serviceName: '',
    from: initialRange.from,
    to: initialRange.to,
  })
  const [appliedParams, setAppliedParams] = useState<ObservabilityFilterParams>(() =>
    buildApiParams({ serviceName: '', ...initialRange }),
  )

  const dashboardQuery = useObservabilityDashboard(appliedParams)
  const healthQuery = useQuery({
    queryKey: ['health'],
    queryFn: fetchHealth,
    staleTime: 60_000,
  })

  const chartData = useMemo(() => {
    const metrics = dashboardQuery.data?.metrics ?? []
    return {
      p95: metrics.map((m) => ({ time: m.timestamp, p95: m.p95_latency_ms })),
      requests: metrics.map((m) => ({ time: m.timestamp, requests: m.request_count })),
      errorRate: metrics.map((m) => ({ time: m.timestamp, errorRate: m.error_rate * 100 })),
      incidents: (dashboardQuery.data?.incidents ?? []).map((i) => ({
        time: i.timestamp,
        created: i.created,
        resolved: i.resolved,
      })),
    }
  }, [dashboardQuery.data])

  const services = dashboardQuery.data?.services ?? []
  const summary = dashboardQuery.data?.summary
  const chartsLoading = dashboardQuery.isLoading && !dashboardQuery.data

  return (
    <div className="space-y-6">
      <PageHeader
        title="Observability"
        description="Service metrics and incident trends from a single optimized dashboard API."
      />

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Filters</CardTitle>
        </CardHeader>
        <CardContent>
          <DashboardFilters
            values={filterValues}
            services={services}
            onChange={setFilterValues}
            onApply={() => setAppliedParams(buildApiParams(filterValues))}
            loading={dashboardQuery.isFetching}
          />
        </CardContent>
      </Card>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {chartsLoading ? (
          <>
            <Skeleton className="h-28 rounded-xl" />
            <Skeleton className="h-28 rounded-xl" />
            <Skeleton className="h-28 rounded-xl" />
            <Skeleton className="h-28 rounded-xl" />
          </>
        ) : (
          <>
            <StatCard
              title="Platform status"
              value={healthQuery.data?.status === 'ok' ? 'Healthy' : 'Degraded'}
              hint={[
                `Postgres ${healthQuery.data?.postgres ?? '—'}`,
                `Redis ${healthQuery.data?.redis ?? '—'}`,
                healthQuery.data?.opensearch ? `OpenSearch ${healthQuery.data.opensearch}` : null,
              ]
                .filter(Boolean)
                .join(' · ')}
              icon={healthQuery.isLoading ? Gauge : CheckCircle2}
            />
            <StatCard
              title="Open incidents"
              value={String(summary?.open_incidents ?? 0)}
              hint={filterValues.serviceName || 'All services'}
              icon={AlertTriangle}
              trend={(summary?.open_incidents ?? 0) > 0 ? 'up' : 'neutral'}
            />
            <StatCard
              title="Avg error rate"
              value={summary ? formatPercent(summary.avg_error_rate) : '—'}
              hint={`${(summary?.total_requests ?? 0).toLocaleString()} requests in range`}
              icon={Gauge}
            />
            <StatCard
              title="Latest P95"
              value={summary ? formatLatency(summary.latest_p95_latency_ms) : '—'}
              hint="Most recent metric window"
              icon={Server}
            />
          </>
        )}
      </div>

      {dashboardQuery.isError ? (
        <p className="text-sm text-destructive">{getApiErrorMessage(dashboardQuery.error)}</p>
      ) : null}

      <div className="grid gap-4 lg:grid-cols-2">
        {chartsLoading ? (
          <>
            <ChartSkeleton title="P95 latency" />
            <ChartSkeleton title="Request volume" />
            <ChartSkeleton title="Error rate" />
            <ChartSkeleton title="Incident trend" />
          </>
        ) : (
          <>
            <P95LatencyChart data={chartData.p95} />
            <RequestVolumeChart data={chartData.requests} />
            <ErrorRateChart data={chartData.errorRate} />
            <IncidentTrendChart data={chartData.incidents} />
          </>
        )}
      </div>
    </div>
  )
}
