import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export interface DashboardFilterValues {
  serviceName: string
  from: string
  to: string
}

interface DashboardFiltersProps {
  values: DashboardFilterValues
  services: string[]
  onChange: (values: DashboardFilterValues) => void
  onApply: () => void
  loading?: boolean
}

export function DashboardFilters({ values, services, onChange, onApply, loading }: DashboardFiltersProps) {
  return (
    <form
      className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4"
      onSubmit={(e) => {
        e.preventDefault()
        onApply()
      }}
    >
      <div className="space-y-2">
        <Label htmlFor="dash-service">Service</Label>
        <select
          id="dash-service"
          className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm"
          value={values.serviceName}
          onChange={(e) => onChange({ ...values, serviceName: e.target.value })}
        >
          <option value="">All services</option>
          {services.map((service) => (
            <option key={service} value={service}>
              {service}
            </option>
          ))}
        </select>
      </div>
      <div className="space-y-2">
        <Label htmlFor="dash-from">From</Label>
        <Input
          id="dash-from"
          type="date"
          value={values.from}
          onChange={(e) => onChange({ ...values, from: e.target.value })}
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="dash-to">To</Label>
        <Input
          id="dash-to"
          type="date"
          value={values.to}
          onChange={(e) => onChange({ ...values, to: e.target.value })}
        />
      </div>
      <div className="flex items-end">
        <Button type="submit" className="w-full" disabled={loading}>
          Apply filters
        </Button>
      </div>
    </form>
  )
}
