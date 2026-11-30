import type { Role, Session } from './types'
import { ROLE_LABEL } from './types'

const STORAGE_KEY = 'aigw.console.session'

export function readSession(): Session | null {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Session
    if ((parsed.role !== 'operator' && parsed.role !== 'tenant') || !parsed.token) return null
    return parsed
  } catch {
    return null
  }
}

export function writeSession(session: Session): Session {
  const normalized: Session = {
    ...session,
    displayName: session.displayName || ROLE_LABEL[session.role],
  }
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify(normalized))
  return normalized
}

export function clearSession(): void {
  sessionStorage.removeItem(STORAGE_KEY)
}

export function canAccessPath(role: Role, pathname: string): boolean {
  const path = pathname.replace(/\/+$/, '') || '/'
  if (path === '/' || path === '/usage') return true
  if (role === 'operator') {
    return path === '/channels' || path === '/models' || path === '/audit'
  }
  return path === '/api-keys' || path === '/billing'
}
