import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'
import { api, setSessionToken } from '../../api/client'
import { clearSession, readSession, writeSession } from './session'
import type { Role, Session } from './types'
import { ROLE_LABEL } from './types'

type AuthContextValue = {
  session: Session | null
  login: (username: string, password: string) => Promise<void>
  register: (username: string, password: string, displayName?: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

function hydrate(session: Session | null) {
  setSessionToken(session?.token ?? null)
  return session
}

function applyAuthResponse(res: {
  token: string
  role: string
  tenant_id: string
  username: string
  display_name?: string
  project_id?: string
}): Session {
  let role: Role = 'user'
  if (res.role === 'admin' || res.role === 'operator' || res.role === 'readonly') {
    role = res.role
  } else if (res.role === 'user' || res.role === 'tenant') {
    role = 'user'
  }
  const next = writeSession({
    role,
    token: res.token,
    tenantId: res.tenant_id,
    username: res.username,
    displayName: res.display_name || ROLE_LABEL[role],
    projectId: res.project_id || undefined,
  })
  setSessionToken(next.token)
  return next
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(() => hydrate(readSession()))

  const value = useMemo<AuthContextValue>(
    () => ({
      session,
      login: async (username, password) => {
        const res = await api.post<{
          token: string
          role: string
          tenant_id: string
          username: string
          display_name?: string
          project_id?: string
        }>('/api/auth/login', { username, password })
        setSession(applyAuthResponse(res))
      },
      register: async (username, password, displayName) => {
        const res = await api.post<{
          token: string
          role: string
          tenant_id: string
          username: string
          display_name?: string
          project_id?: string
        }>('/api/auth/register', { username, password, display_name: displayName })
        setSession(applyAuthResponse(res))
      },
      logout: () => {
        clearSession()
        setSessionToken(null)
        setSession(null)
      },
    }),
    [session],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return ctx
}
