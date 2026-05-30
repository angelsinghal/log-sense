import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { formatChartTime } from '@/components/dashboard/chart-utils'

export function RequestVolumeChart({
  data,
}: {
  data: { time: string; requests: number }[]
}) {
  return (
    <Card className="h-full">
      <CardHeader className="pb-2">
        <CardTitle className="text-base">Request volume</CardTitle>
        <CardDescription>Requests per aggregation window</CardDescription>
      </CardHeader>
      <CardContent className="h-[220px]">
        {data.length === 0 ? (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">No data</div>
        ) : (
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={data} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
              <CartesianGrid strokeDasharray="3 3" className="stroke-border/60" />
              <XAxis dataKey="time" tickFormatter={formatChartTime} tick={{ fontSize: 11 }} minTickGap={28} />
              <YAxis allowDecimals={false} tick={{ fontSize: 11 }} width={40} />
              <Tooltip
                labelFormatter={formatChartTime}
                formatter={(value: number) => [value.toLocaleString(), 'Requests']}
              />
              <Bar dataKey="requests" fill="#6366f1" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  )
}
