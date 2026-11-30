import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'
import { api, setSessionToken } from '../../api/client'
import { clearSession, readSession, writeSession } from './session'
import type { Role, Session } from './types'
import { DEMO_CREDENTIALS, ROLE_LABEL } from './types'

type AuthContextValue = {
  session: Session | null
  login: (role: Role) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

function hydrate(session: Session | null) {
  setSessionToken(session?.token ?? null)
  return session
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(() => hydrate(readSession()))

  const value = useMemo<AuthContextValue>(
    () => ({
      session,
      login: async (role) => {
        const cred = DEMO_CREDENTIALS[role]
        const path = role === 'operator' ? '/api/admin/login' : '/api/tenant/login'
        const res = await api.post<{
          token: string
          role: Role
          tenant_id: string
          username: string
        }>(path, cred)
        const next = writeSession({
          role: res.role,
          token: res.token,
          tenantId: res.tenant_id,
          username: res.username,
          displayName: ROLE_LABEL[res.role],
        })
        setSessionToken(next.token)
        setSession(next)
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
