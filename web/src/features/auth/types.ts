export type Role = 'operator' | 'tenant'

export type Session = {
  role: Role
  displayName: string
}

export const ROLE_HOME: Record<Role, string> = {
  operator: '/',
  tenant: '/',
}

export const ROLE_LABEL: Record<Role, string> = {
  operator: '平台运营',
  tenant: '租户用户',
}
