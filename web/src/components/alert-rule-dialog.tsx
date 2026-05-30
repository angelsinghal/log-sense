import { useEffect, useState } from 'react'
import { Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useCreateAlertRule, useUpdateAlertRule } from '@/hooks/use-alert-rules'
import { getApiErrorMessage } from '@/services/api/client'
import type { AlertOperator, AlertRule, MetricType } from '@/services/api/types'
import { toastError, toastSuccess } from '@/lib/toast'

interface AlertRuleDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  rule?: AlertRule | null
}

const metricOptions: { value: MetricType; label: string; hint: string }[] = [
  { value: 'error_rate', label: 'Error rate', hint: '0–1 (e.g. 0.05 = 5%)' },
  { value: 'p95_latency', label: 'P95 latency (ms)', hint: 'milliseconds (e.g. 1000)' },
]

const operatorOptions: { value: AlertOperator; label: string }[] = [
  { value: 'gt', label: '>' },
  { value: 'gte', label: '>=' },
  { value: 'lt', label: '<' },
  { value: 'lte', label: '<=' },
  { value: 'eq', label: '=' },
]

export function AlertRuleDialog({ open, onOpenChange, rule }: AlertRuleDialogProps) {
  const isEdit = Boolean(rule)
  const createRule = useCreateAlertRule()
  const updateRule = useUpdateAlertRule()
  const isPending = createRule.isPending || updateRule.isPending

  const [name, setName] = useState('')
  const [metricType, setMetricType] = useState<MetricType>('error_rate')
  const [operator, setOperator] = useState<AlertOperator>('gt')
  const [threshold, setThreshold] = useState('0.05')
  const [serviceName, setServiceName] = useState('')
  const [enabled, setEnabled] = useState(true)

  useEffect(() => {
    if (!open) return
    if (rule) {
      setName(rule.name)
      setMetricType(rule.metric_type)
      setOperator(rule.operator)
      setThreshold(String(rule.threshold))
      setServiceName(rule.service_name ?? '')
      setEnabled(rule.enabled)
    } else {
      setName('')
      setMetricType('error_rate')
      setOperator('gt')
      setThreshold('0.05')
      setServiceName('')
      setEnabled(true)
    }
  }, [open, rule])

  async function handleSubmit(event: React.FormEvent) {
    event.preventDefault()
    const parsedThreshold = Number(threshold)
    if (Number.isNaN(parsedThreshold)) {
      toastError('Threshold must be a number')
      return
    }

    const payload = {
      name: name.trim(),
      metric_type: metricType,
      operator,
      threshold: parsedThreshold,
      service_name: serviceName.trim() || undefined,
      enabled,
    }

    try {
      if (isEdit && rule) {
        await updateRule.mutateAsync({ id: rule.id, payload })
        toastSuccess('Alert rule updated')
      } else {
        await createRule.mutateAsync(payload)
        toastSuccess('Alert rule created')
      }
      onOpenChange(false)
    } catch (error) {
      toastError(getApiErrorMessage(error, isEdit ? 'Failed to update rule' : 'Failed to create rule'))
    }
  }

  const activeHint = metricOptions.find((m) => m.value === metricType)?.hint

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-md">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>{isEdit ? 'Edit alert rule' : 'Create alert rule'}</DialogTitle>
            <DialogDescription>
              Rules are evaluated each worker cycle against aggregated metrics. Leave service blank to
              apply to all services.
            </DialogDescription>
          </DialogHeader>

          <div className="grid gap-4 py-4">
            <div className="space-y-2">
              <Label htmlFor="rule-name">Name</Label>
              <Input
                id="rule-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="High error rate"
                required
                disabled={isPending}
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="rule-metric">Metric</Label>
                <select
                  id="rule-metric"
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:opacity-50"
                  value={metricType}
                  onChange={(e) => setMetricType(e.target.value as MetricType)}
                  disabled={isPending}
                >
                  {metricOptions.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="rule-operator">Operator</Label>
                <select
                  id="rule-operator"
                  className="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:opacity-50"
                  value={operator}
                  onChange={(e) => setOperator(e.target.value as AlertOperator)}
                  disabled={isPending}
                >
                  {operatorOptions.map((opt) => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="rule-threshold">Threshold</Label>
              <Input
                id="rule-threshold"
                type="number"
                step="any"
                min={0}
                max={metricType === 'error_rate' ? 1 : undefined}
                value={threshold}
                onChange={(e) => setThreshold(e.target.value)}
                required
                disabled={isPending}
              />
              {activeHint ? <p className="text-xs text-muted-foreground">{activeHint}</p> : null}
            </div>

            <div className="space-y-2">
              <Label htmlFor="rule-service">Service (optional)</Label>
              <Input
                id="rule-service"
                value={serviceName}
                onChange={(e) => setServiceName(e.target.value)}
                placeholder="All services"
                disabled={isPending}
              />
            </div>

            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={enabled}
                onChange={(e) => setEnabled(e.target.checked)}
                disabled={isPending}
                className="h-4 w-4 rounded border"
              />
              Enabled
            </label>
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={isPending}>
              Cancel
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? (
                <>
                  <Loader2 className="h-4 w-4 animate-spin" />
                  Saving…
                </>
              ) : isEdit ? (
                'Save changes'
              ) : (
                'Create rule'
              )}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
