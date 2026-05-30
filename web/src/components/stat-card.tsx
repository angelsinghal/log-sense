import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { cn } from '@/lib/utils'
import type { LucideIcon } from 'lucide-react'

interface StatCardProps {
  title: string
  value: string
  hint?: string
  icon: LucideIcon
  trend?: 'up' | 'down' | 'neutral'
}

export function StatCard({ title, value, hint, icon: Icon, trend = 'neutral' }: StatCardProps) {
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
        <CardTitle className="text-sm font-medium text-muted-foreground">{title}</CardTitle>
        <Icon className="h-4 w-4 text-muted-foreground" />
      </CardHeader>
      <CardContent>
        <div className="text-2xl font-bold">{value}</div>
        {hint ? (
          <p
            className={cn(
              'mt-1 text-xs',
              trend === 'up' && 'text-destructive',
              trend === 'down' && 'text-emerald-600 dark:text-emerald-400',
              trend === 'neutral' && 'text-muted-foreground',
            )}
          >
            {hint}
          </p>
        ) : null}
      </CardContent>
    </Card>
  )
}
