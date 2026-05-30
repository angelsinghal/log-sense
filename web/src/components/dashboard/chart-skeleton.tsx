import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'

export function ChartSkeleton({ title }: { title: string }) {
  return (
    <Card className="h-full">
      <CardHeader className="pb-2">
        <Skeleton className="h-5 w-32" />
        <Skeleton className="mt-2 h-3 w-48" />
      </CardHeader>
      <CardContent className="h-[220px]">
        <Skeleton className="h-full w-full rounded-md" />
        <span className="sr-only">Loading {title}</span>
      </CardContent>
    </Card>
  )
}
