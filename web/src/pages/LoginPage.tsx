import { Navigate } from 'react-router-dom'
import { LoginPanel } from '../features/auth/LoginPanel'
import { useAuth } from '../features/auth/AuthContext'
import { ROLE_HOME } from '../features/auth/types'

export function LoginPage() {
  const { session } = useAuth()
  if (session) {
    return <Navigate to={ROLE_HOME[session.role]} replace />
  }
  return <LoginPanel />
}
