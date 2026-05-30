import { NavLink } from 'react-router-dom'
import {
  Activity,
  AlertTriangle,
  Bell,
  CalendarClock,
  LayoutDashboard,
  ScrollText,
  Users,
} from 'lucide-react'
import { useAuth } from '@/hooks/use-auth'
import { cn } from '@/lib/utils'

const navItems = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard, end: true, adminOnly: false },
  { to: '/incidents', label: 'Incidents', icon: AlertTriangle, adminOnly: false },
  { to: '/logs', label: 'Logs', icon: ScrollText, adminOnly: false },
  { to: '/alert-rules', label: 'Alert Rules', icon: Bell, adminOnly: false },
  { to: '/on-call', label: 'On-call Schedule', icon: CalendarClock, adminOnly: false },
  { to: '/users', label: 'Users', icon: Users, adminOnly: true },
] as const

export function AppSidebar() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'

  const visibleItems = navItems.filter((item) => !item.adminOnly || isAdmin)
  return (
    <aside className="flex h-full w-60 flex-col border-r border-sidebar-border bg-sidebar text-sidebar-foreground">
      <div className="flex h-14 items-center gap-2 border-b border-sidebar-border px-4">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
          <Activity className="h-4 w-4" />
        </div>
        <div>
          <p className="text-sm font-semibold leading-none">LogSense</p>
          <p className="text-xs text-muted-foreground">Observability</p>
        </div>
      </div>

      <nav className="flex-1 space-y-1 p-3">
        {visibleItems.map(({ to, label, icon: Icon, ...rest }) => (
          <NavLink
            key={to}
            to={to}
            end={'end' in rest ? rest.end : false}
            className={({ isActive }) =>
              cn(
                'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                isActive
                  ? 'bg-sidebar-accent text-foreground'
                  : 'text-muted-foreground hover:bg-sidebar-accent/60 hover:text-foreground',
              )
            }
          >
            <Icon className="h-4 w-4 shrink-0" />
            {label}
          </NavLink>
        ))}
      </nav>

      <div className="border-t border-sidebar-border p-3 text-xs text-muted-foreground">
        v0.1.0 · API /api/v1
      </div>
    </aside>
  )
}
