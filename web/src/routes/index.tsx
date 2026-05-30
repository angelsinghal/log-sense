import { Navigate, Route, Routes } from 'react-router-dom'
import { AdminRoute } from '@/components/admin-route'
import { ProtectedRoute } from '@/components/protected-route'
import { AppLayout } from '@/layouts/app-layout'
import { AuthLayout } from '@/layouts/auth-layout'
import { AlertRulesPage } from '@/pages/alert-rules'
import { DashboardPage } from '@/pages/dashboard'
import { IncidentsPage } from '@/pages/incidents'
import { LoginPage } from '@/pages/login'
import { LogsPage } from '@/pages/logs'
import { OnCallSchedulePage } from '@/pages/on-call'
import { UsersPage } from '@/pages/users'

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<AuthLayout />}>
        <Route path="/login" element={<LoginPage />} />
      </Route>

      <Route element={<ProtectedRoute />}>
        <Route element={<AppLayout />}>
          <Route index element={<DashboardPage />} />
          <Route path="incidents" element={<IncidentsPage />} />
          <Route path="logs" element={<LogsPage />} />
          <Route path="alert-rules" element={<AlertRulesPage />} />
          <Route path="on-call" element={<OnCallSchedulePage />} />
          <Route element={<AdminRoute />}>
            <Route path="users" element={<UsersPage />} />
          </Route>
        </Route>
      </Route>

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
