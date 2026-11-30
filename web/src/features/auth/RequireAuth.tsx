import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { canAccessPath } from './session'
import { useAuth } from './AuthContext'
import { ROLE_HOME } from './types'

export function RequireAuth({ children }: { children: ReactNode }) {
  const { session } = useAuth()
  const location = useLocation()

  if (!session) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }

  if (!canAccessPath(session.role, location.pathname)) {
    return <Navigate to={ROLE_HOME[session.role]} replace />
  }

  return children
}
