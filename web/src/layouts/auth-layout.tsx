import { Outlet } from 'react-router-dom'
import { Activity } from 'lucide-react'

export function AuthLayout() {
  return (
    <div className="grid min-h-screen lg:grid-cols-2">
      <div className="relative hidden flex-col justify-between bg-zinc-950 p-10 text-white lg:flex">
        <div className="flex items-center gap-2">
          <Activity className="h-6 w-6 text-violet-400" />
          <span className="text-lg font-semibold">LogSense</span>
        </div>
        <div className="space-y-4">
          <h2 className="text-3xl font-semibold leading-tight">
            AI-powered observability for backend teams
          </h2>
          <p className="max-w-md text-sm text-zinc-400">
            Ingest logs, detect anomalies, and get plain-English incident summaries — built for
            on-call engineers.
          </p>
        </div>
        <p className="text-xs text-zinc-500">© {new Date().getFullYear()} LogSense</p>
      </div>
      <div className="flex items-center justify-center p-6">
        <Outlet />
      </div>
    </div>
  )
}
