export type Role = 'admin' | 'user'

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
  currency: string
  status: string
  created_at: string
}

export const ROLE_HOME: Record<Role, string> = {
  admin: '/',
  user: '/',
}

export const ROLE_LABEL: Record<Role, string> = {
  admin: '管理员',
  user: '用户',
}
