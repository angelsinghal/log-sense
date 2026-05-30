import { useCallback, useMemo, useState } from 'react'
import { Pause, Play, RefreshCw, Search } from 'lucide-react'
import { ErrorDistributionChart } from '@/components/logs/error-distribution-chart'
import { LogLevelBadge } from '@/components/logs/log-level-badge'
import { LogVolumeChart } from '@/components/logs/log-volume-chart'
import { PageHeader } from '@/components/page-header'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { useLogAnalytics, useLogSearch } from '@/hooks/use-logs'
import { HighlightText } from '@/lib/highlight'
import { formatDate } from '@/lib/utils'
import { getApiErrorMessage } from '@/services/api/client'
import type { LogFilterParams, LogSearchParams } from '@/services/api/logs'

const PAGE_SIZE = 25
const AUTO_REFRESH_MS = 10_000

function toDateInputValue(date: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

function defaultRange() {
  const to = new Date()
  const from = new Date(to.getTime() - 24 * 60 * 60 * 1000)
  return { from: toDateInputValue(from), to: toDateInputValue(to) }
}

function buildFilterParams(input: {
  query: string
  serviceName: string
  level: string
  from: string
  to: string
}): LogFilterParams {
  const params: LogFilterParams = {}
  if (input.query.trim()) params.q = input.query.trim()
  if (input.serviceName.trim()) params.service_name = input.serviceName.trim()
  if (input.level) params.level = input.level
  if (input.from) params.from = new Date(`${input.from}T00:00:00`).toISOString()
  if (input.to) params.to = new Date(`${input.to}T23:59:59`).toISOString()
  return params
}

export function LogsPage() {
  const initialRange = useMemo(() => defaultRange(), [])
  const [query, setQuery] = useState('')
  const [serviceName, setServiceName] = useState('')
  const [level, setLevel] = useState('')
  const [from, setFrom] = useState(initialRange.from)
  const [to, setTo] = useState(initialRange.to)
  const [page, setPage] = useState(1)
  const [autoRefresh, setAutoRefresh] = useState(false)
  const [filterParams, setFilterParams] = useState<LogFilterParams>(() =>
    buildFilterParams({ query: '', serviceName: '', level: '', from: initialRange.from, to: initialRange.to }),
  )

  const searchParams: LogSearchParams = useMemo(
    () => ({ ...filterParams, page, page_size: PAGE_SIZE }),
    [filterParams, page],
  )

  const queryOptions = {
    refetchInterval: autoRefresh ? AUTO_REFRESH_MS : (false as const),
  }

  const searchQuery = useLogSearch(searchParams, queryOptions)
  const analyticsQuery = useLogAnalytics(filterParams, queryOptions)

  const totalPages = useMemo(() => {
    if (!searchQuery.data) return 1
    return Math.max(1, Math.ceil(searchQuery.data.total / searchQuery.data.page_size))
  }, [searchQuery.data])

  const applyFilters = useCallback(
    (nextPage = 1) => {
      setPage(nextPage)
      setFilterParams(buildFilterParams({ query, serviceName, level, from, to }))
    },
    [query, serviceName, level, from, to],
  )

  const isRefreshing = searchQuery.isFetching || analyticsQuery.isFetching

  return (
    <div className="space-y-6">
      <PageHeader
        title="Log Explorer"
        description="Kibana-style search over OpenSearch with live charts and paginated results."
        actions={
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant={autoRefresh ? 'default' : 'outline'}
              size="sm"
              onClick={() => setAutoRefresh((value) => !value)}
            >
              {autoRefresh ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
              Auto-refresh {autoRefresh ? 'on' : 'off'}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={isRefreshing}
              onClick={() => {
                searchQuery.refetch()
                analyticsQuery.refetch()
              }}
            >
              <RefreshCw className={`h-4 w-4 ${isRefreshing ? 'animate-spin' : ''}`} />
              Refresh
            </Button>
          </div>
        }
      />

      <Card className="border-primary/20 bg-card/80 shadow-sm">
        <CardContent className="pt-6">
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              applyFilters(1)
            }}
          >
            <div className="flex flex-col gap-3 lg:flex-row">
              <div className="relative flex-1">
                <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  className="pl-9 font-mono text-sm"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder='Search message or service (e.g. "timeout" OR payments)'
                />
              </div>
              <Button type="submit" className="lg:w-32">
                Run query
              </Button>
            </div>

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              <div className="space-y-2">
                <Label htmlFor="filter-service">Service</Label>
                <Input
                  id="filter-service"
                  value={serviceName}
                  onChange={(e) => setServiceName(e.target.value)}
                  placeholder="payments-api"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="filter-level">Level</Label>
                <select
                  id="filter-level"
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm"
                  value={level}
                  onChange={(e) => setLevel(e.target.value)}
                >
                  <option value="">All levels</option>
                  <option value="info">info</option>
                  <option value="warn">warn</option>
                  <option value="error">error</option>
                </select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="filter-from">From</Label>
                <Input
                  id="filter-from"
                  type="date"
                  value={from}
                  onChange={(e) => setFrom(e.target.value)}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="filter-to">To</Label>
                <Input
                  id="filter-to"
                  type="date"
                  value={to}
                  onChange={(e) => setTo(e.target.value)}
                />
              </div>
            </div>
          </form>
        </CardContent>
      </Card>

      <div className="grid gap-4 lg:grid-cols-2">
        <LogVolumeChart
          data={analyticsQuery.data?.volume ?? []}
          interval={analyticsQuery.data?.interval}
          loading={analyticsQuery.isLoading}
        />
        <ErrorDistributionChart
          data={analyticsQuery.data?.level_counts ?? []}
          loading={analyticsQuery.isLoading}
        />
      </div>

      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-4 space-y-0">
          <div>
            <CardTitle>Log stream</CardTitle>
            <CardDescription>
              {searchQuery.data
                ? `${searchQuery.data.total.toLocaleString()} events · page ${page} of ${totalPages}`
                : 'Searching…'}
              {analyticsQuery.data ? ` · ${analyticsQuery.data.total.toLocaleString()} in range` : null}
            </CardDescription>
          </div>
          {autoRefresh ? (
            <span className="text-xs text-muted-foreground">Refreshing every {AUTO_REFRESH_MS / 1000}s</span>
          ) : null}
        </CardHeader>
        <CardContent>
          {searchQuery.isLoading && !searchQuery.data ? (
            <div className="space-y-2">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : searchQuery.isError ? (
            <p className="text-sm text-destructive">{getApiErrorMessage(searchQuery.error)}</p>
          ) : (searchQuery.data?.items.length ?? 0) === 0 ? (
            <p className="text-sm text-muted-foreground">No logs match your query. Try widening the date range.</p>
          ) : (
            <>
              <div className="overflow-x-auto rounded-lg border font-mono text-xs">
                <table className="w-full">
                  <thead>
                    <tr className="border-b bg-muted/50 text-left text-[11px] uppercase tracking-wide text-muted-foreground">
                      <th className="whitespace-nowrap px-3 py-2.5">@timestamp</th>
                      <th className="px-3 py-2.5">service</th>
                      <th className="px-3 py-2.5">level</th>
                      <th className="px-3 py-2.5">status</th>
                      <th className="min-w-[320px] px-3 py-2.5">message</th>
                    </tr>
                  </thead>
                  <tbody>
                    {searchQuery.data?.items.map((log) => (
                      <tr
                        key={log.id}
                        className="border-b border-border/60 transition-colors hover:bg-muted/30 last:border-0"
                      >
                        <td className="whitespace-nowrap px-3 py-2 text-muted-foreground">
                          {formatDate(log.timestamp)}
                        </td>
                        <td className="px-3 py-2">
                          <HighlightText text={log.service_name} query={filterParams.q ?? ''} />
                        </td>
                        <td className="px-3 py-2">
                          <LogLevelBadge level={log.level} />
                        </td>
                        <td className="px-3 py-2 text-muted-foreground">{log.status_code || '—'}</td>
                        <td className="max-w-xl px-3 py-2">
                          <HighlightText
                            text={log.message || '—'}
                            query={filterParams.q ?? ''}
                            className="break-words whitespace-pre-wrap"
                          />
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                <p className="text-xs text-muted-foreground">
                  Showing {(page - 1) * PAGE_SIZE + 1}–
                  {Math.min(page * PAGE_SIZE, searchQuery.data?.total ?? 0)} of{' '}
                  {searchQuery.data?.total.toLocaleString()}
                </p>
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={page <= 1 || searchQuery.isFetching}
                    onClick={() => applyFilters(page - 1)}
                  >
                    Previous
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={page >= totalPages || searchQuery.isFetching}
                    onClick={() => applyFilters(page + 1)}
                  >
                    Next
                  </Button>
                </div>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
