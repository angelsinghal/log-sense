import {
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { formatChartTime } from '@/components/dashboard/chart-utils'

export function P95LatencyChart({
  data,
}: {
  data: { time: string; p95: number }[]
}) {
  return (
    <Card className="h-full">
      <CardHeader className="pb-2">
        <CardTitle className="text-base">P95 latency</CardTitle>
        <CardDescription>95th percentile response time per window</CardDescription>
      </CardHeader>
      <CardContent className="h-[220px]">
        {data.length === 0 ? (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">No data</div>
        ) : (
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={data} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
              <CartesianGrid strokeDasharray="3 3" className="stroke-border/60" />
              <XAxis dataKey="time" tickFormatter={formatChartTime} tick={{ fontSize: 11 }} minTickGap={28} />
              <YAxis tick={{ fontSize: 11 }} width={48} unit="ms" />
              <Tooltip
                labelFormatter={formatChartTime}
                formatter={(value: number) => [`${value.toFixed(0)} ms`, 'P95']}
              />
              <Line type="monotone" dataKey="p95" stroke="#8b5cf6" strokeWidth={2} dot={false} />
            </LineChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  )
}
