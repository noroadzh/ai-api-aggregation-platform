export type Role = 'operator' | 'tenant'

export type Session = {
  role: Role
  displayName: string
  token: string
  tenantId: string
  username: string
}

export const ROLE_HOME: Record<Role, string> = {
  operator: '/',
  tenant: '/',
}

export const ROLE_LABEL: Record<Role, string> = {
  operator: '平台运营',
  tenant: '租户用户',
}

export const DEMO_CREDENTIALS: Record<Role, { username: string; password: string }> = {
  operator: { username: 'admin', password: 'admin-demo' },
  tenant: { username: 'tenant', password: 'tenant-demo' },
}
