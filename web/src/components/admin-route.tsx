import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '@/hooks/use-auth'
import { toastError } from '@/lib/toast'
import { useEffect, useRef } from 'react'

export function AdminRoute() {
  const { user, isInitializing } = useAuth()
  const notified = useRef(false)

  useEffect(() => {
    if (!isInitializing && user && user.role !== 'admin' && !notified.current) {
      toastError('Admin access required')
      notified.current = true
    }
  }, [isInitializing, user])

  if (isInitializing) {
    return null
  }

  if (!user || user.role !== 'admin') {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}
