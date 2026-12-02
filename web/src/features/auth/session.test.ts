import { describe, expect, it } from 'vitest'
import { canAccessPath } from './session'

describe('canAccessPath', () => {
  it('allows shared routes for both roles', () => {
    expect(canAccessPath('admin', '/')).toBe(true)
    expect(canAccessPath('user', '/usage')).toBe(true)
    expect(canAccessPath('user', '/profile')).toBe(true)
  })

  it('gates admin-only routes', () => {
    expect(canAccessPath('admin', '/channels')).toBe(true)
    expect(canAccessPath('admin', '/audit')).toBe(true)
    expect(canAccessPath('admin', '/users')).toBe(true)
    expect(canAccessPath('admin', '/wallet')).toBe(true)
    expect(canAccessPath('admin', '/pricing')).toBe(true)
    expect(canAccessPath('admin', '/routing')).toBe(true)
    expect(canAccessPath('operator', '/routing')).toBe(true)
    expect(canAccessPath('readonly', '/channels')).toBe(true)
    expect(canAccessPath('user', '/channels')).toBe(false)
    expect(canAccessPath('user', '/models')).toBe(false)
    expect(canAccessPath('user', '/audit')).toBe(false)
    expect(canAccessPath('user', '/users')).toBe(false)
    expect(canAccessPath('user', '/wallet')).toBe(false)
  })

  it('gates user-only routes', () => {
    expect(canAccessPath('user', '/api-keys')).toBe(true)
    expect(canAccessPath('user', '/billing')).toBe(true)
    expect(canAccessPath('user', '/projects')).toBe(true)
    expect(canAccessPath('admin', '/billing')).toBe(false)
  })
})
