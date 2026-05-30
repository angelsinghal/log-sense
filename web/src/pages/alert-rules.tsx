import { useState } from 'react'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { AlertRuleDialog } from '@/components/alert-rule-dialog'
import { PageHeader } from '@/components/page-header'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '@/hooks/use-auth'
import { useAlertRules, useDeleteAlertRule } from '@/hooks/use-alert-rules'
import { formatDate } from '@/lib/utils'
import { toastError, toastSuccess } from '@/lib/toast'
import { getApiErrorMessage } from '@/services/api/client'
import { formatRuleCondition } from '@/services/api/alert-rules'
import type { AlertRule } from '@/services/api/types'

export function AlertRulesPage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const rulesQuery = useAlertRules()
  const deleteRule = useDeleteAlertRule()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingRule, setEditingRule] = useState<AlertRule | null>(null)

  function openCreate() {
    setEditingRule(null)
    setDialogOpen(true)
  }

  function openEdit(rule: AlertRule) {
    setEditingRule(rule)
    setDialogOpen(true)
  }

  async function handleDelete(rule: AlertRule) {
    if (!window.confirm(`Delete rule "${rule.name}"?`)) return
    try {
      await deleteRule.mutateAsync(rule.id)
      toastSuccess('Alert rule deleted')
    } catch (error) {
      toastError(getApiErrorMessage(error, 'Failed to delete rule'))
    }
  }

  return (
    <div className="space-y-8">
      <PageHeader
        title="Alert Rules"
        description="Configure thresholds that drive incident creation in the worker."
        actions={
          isAdmin ? (
            <Button onClick={openCreate}>
              <Plus className="h-4 w-4" />
              Add rule
            </Button>
          ) : undefined
        }
      />

      <Card>
        <CardHeader>
          <CardTitle>Rules</CardTitle>
          <CardDescription>
            Examples: <code className="text-xs">error_rate &gt; 0.05</code>,{' '}
            <code className="text-xs">p95_latency &gt; 1000</code>. Evaluated every worker cycle against
            aggregated metrics.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {rulesQuery.isLoading ? (
            <div className="space-y-2">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-10 w-full" />
            </div>
          ) : rulesQuery.isError ? (
            <p className="text-sm text-destructive">{getApiErrorMessage(rulesQuery.error)}</p>
          ) : rulesQuery.data?.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              No alert rules yet.
              {isAdmin ? ' Create one to start detecting anomalies.' : ''}
            </p>
          ) : (
            <div className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b bg-muted/40 text-left">
                    <th className="px-4 py-3 font-medium">Name</th>
                    <th className="px-4 py-3 font-medium">Condition</th>
                    <th className="px-4 py-3 font-medium">Service</th>
                    <th className="px-4 py-3 font-medium">Status</th>
                    <th className="px-4 py-3 font-medium">Updated</th>
                    {isAdmin ? <th className="px-4 py-3 font-medium" /> : null}
                  </tr>
                </thead>
                <tbody>
                  {rulesQuery.data?.map((rule) => (
                    <tr key={rule.id} className="border-b last:border-0">
                      <td className="px-4 py-3 font-medium">{rule.name}</td>
                      <td className="px-4 py-3 font-mono text-xs text-muted-foreground">
                        {formatRuleCondition(rule)}
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">
                        {rule.service_name?.trim() ? rule.service_name : 'All services'}
                      </td>
                      <td className="px-4 py-3">
                        <Badge variant={rule.enabled ? 'default' : 'secondary'}>
                          {rule.enabled ? 'Enabled' : 'Disabled'}
                        </Badge>
                      </td>
                      <td className="px-4 py-3 text-muted-foreground">{formatDate(rule.updated_at)}</td>
                      {isAdmin ? (
                        <td className="px-4 py-3">
                          <div className="flex justify-end gap-1">
                            <Button variant="ghost" size="icon" onClick={() => openEdit(rule)} aria-label="Edit">
                              <Pencil className="h-4 w-4" />
                            </Button>
                            <Button
                              variant="ghost"
                              size="icon"
                              onClick={() => handleDelete(rule)}
                              disabled={deleteRule.isPending}
                              aria-label="Delete"
                            >
                              <Trash2 className="h-4 w-4 text-destructive" />
                            </Button>
                          </div>
                        </td>
                      ) : null}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      {isAdmin ? (
        <AlertRuleDialog
          open={dialogOpen}
          onOpenChange={setDialogOpen}
          rule={editingRule}
        />
      ) : null}
    </div>
  )
}
