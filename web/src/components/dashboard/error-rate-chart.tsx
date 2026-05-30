import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { formatChartTime } from '@/components/dashboard/chart-utils'

export function ErrorRateChart({
  data,
}: {
  data: { time: string; errorRate: number }[]
}) {
  return (
    <Card className="h-full">
      <CardHeader className="pb-2">
        <CardTitle className="text-base">Error rate</CardTitle>
        <CardDescription>Fraction of requests that failed per window</CardDescription>
      </CardHeader>
      <CardContent className="h-[220px]">
        {data.length === 0 ? (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">No data</div>
        ) : (
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={data} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
              <defs>
                <linearGradient id="errorRateFill" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="#ef4444" stopOpacity={0.35} />
                  <stop offset="95%" stopColor="#ef4444" stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" className="stroke-border/60" />
              <XAxis dataKey="time" tickFormatter={formatChartTime} tick={{ fontSize: 11 }} minTickGap={28} />
              <YAxis tick={{ fontSize: 11 }} width={44} tickFormatter={(v) => `${v}%`} />
              <Tooltip
                labelFormatter={formatChartTime}
                formatter={(value: number) => [`${value.toFixed(2)}%`, 'Error rate']}
              />
              <Area
                type="monotone"
                dataKey="errorRate"
                stroke="#ef4444"
                fill="url(#errorRateFill)"
                strokeWidth={2}
              />
            </AreaChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  )
}
