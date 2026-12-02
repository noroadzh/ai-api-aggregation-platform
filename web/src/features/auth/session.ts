import type { Role, Session } from './types'
import { canMutate, isStaff, ROLE_LABEL } from './types'

const STORAGE_KEY = 'aigw.console.session'

function normalizeRole(role: string): Role | null {
  if (role === 'admin' || role === 'operator' || role === 'readonly') return role
  if (role === 'user' || role === 'tenant') return 'user'
  return null
}

export function readSession(): Session | null {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Session & { role: string }
    const role = normalizeRole(parsed.role)
    if (!role || !parsed.token) return null
    return { ...parsed, role }
  } catch {
    return null
  }
}

export function writeSession(session: Session): Session {
  const role = normalizeRole(session.role) ?? session.role
  const normalized: Session = {
    ...session,
    role,
    displayName: session.displayName || ROLE_LABEL[role],
  }
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify(normalized))
  return normalized
}

export function clearSession(): void {
  sessionStorage.removeItem(STORAGE_KEY)
}

export function canAccessPath(role: Role, pathname: string): boolean {
  const path = pathname.replace(/\/+$/, '') || '/'
  if (path === '/' || path === '/usage' || path === '/profile') return true
  if (isStaff(role)) {
    return (
      path === '/channels' ||
      path === '/models' ||
      path === '/pricing' ||
      path === '/routing' ||
      path === '/audit' ||
      path === '/users' ||
      path === '/wallet'
    )
  }
  return path === '/api-keys' || path === '/billing' || path === '/projects'
}

export { canMutate, isStaff }
