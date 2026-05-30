import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { fetchMe, login as loginRequest, logout as logoutRequest } from '@/services/api/auth'
import { getApiErrorMessage, setUnauthorizedHandler } from '@/services/api/client'
import type { LoginRequest, UserProfile } from '@/services/api/types'
import { toastError, toastSuccess } from '@/lib/toast'

interface AuthContextValue {
  user: UserProfile | null
  isAuthenticated: boolean
  isInitializing: boolean
  isLoading: boolean
  login: (credentials: LoginRequest) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<UserProfile | null>(null)
  const [isInitializing, setIsInitializing] = useState(true)
  const [isLoading, setIsLoading] = useState(false)

  const isAuthenticated = Boolean(user)

  const clearSession = useCallback(() => {
    setUser(null)
  }, [])

  const refreshSession = useCallback(async () => {
    try {
      const profile = await fetchMe()
      setUser(profile)
      return true
    } catch {
      setUser(null)
      return false
    }
  }, [])

  useEffect(() => {
    let cancelled = false

    async function bootstrap() {
      setIsInitializing(true)
      try {
        await refreshSession()
      } finally {
        if (!cancelled) {
          setIsInitializing(false)
        }
      }
    }

    bootstrap()
    return () => {
      cancelled = true
    }
  }, [refreshSession])

  useEffect(() => {
    setUnauthorizedHandler(() => {
      clearSession()
    })
    return () => setUnauthorizedHandler(null)
  }, [clearSession])

  const login = useCallback(async (credentials: LoginRequest) => {
    setIsLoading(true)
    try {
      const profile = await loginRequest(credentials)
      setUser(profile)
      toastSuccess(`Welcome back, ${profile.name}`)
    } catch (error) {
      const message = getApiErrorMessage(error, 'Login failed')
      toastError(message)
      throw error
    } finally {
      setIsLoading(false)
    }
  }, [])

  const logout = useCallback(async () => {
    setIsLoading(true)
    try {
      await logoutRequest()
      clearSession()
      toastSuccess('Signed out successfully')
    } catch (error) {
      clearSession()
      toastError(getApiErrorMessage(error, 'Sign out failed'))
    } finally {
      setIsLoading(false)
    }
  }, [clearSession])

  const value = useMemo(
    () => ({
      user,
      isAuthenticated,
      isInitializing,
      isLoading,
      login,
      logout,
    }),
    [user, isAuthenticated, isInitializing, isLoading, login, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return context
}
