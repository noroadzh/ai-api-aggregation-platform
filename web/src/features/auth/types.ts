export type Role = 'admin' | 'operator' | 'readonly' | 'user'

export type Session = {
  role: Role
  displayName: string
  token: string
  tenantId: string
  username: string
  projectId?: string
}

export type ConsoleUser = {
  id: string
  username: string
  display_name: string
  role: Role
  tenant_id: string
  project_id?: string
  balance_micro: number
  balance_display_minor?: number
  currency: string
  status: string
  created_at: string
}

export const ROLE_HOME: Record<Role, string> = {
  admin: '/',
  operator: '/',
  readonly: '/',
  user: '/',
}

export const ROLE_LABEL: Record<Role, string> = {
  admin: '管理员',
  operator: '运营',
  readonly: '只读运营',
  user: '用户',
}

export function isStaff(role: Role): boolean {
  return role === 'admin' || role === 'operator' || role === 'readonly'
}

export function canMutate(role: Role): boolean {
  return role === 'admin' || role === 'operator'
}
