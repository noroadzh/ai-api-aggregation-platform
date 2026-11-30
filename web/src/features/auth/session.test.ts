import { describe, expect, it } from 'vitest'
import { canAccessPath } from './session'

describe('canAccessPath', () => {
  it('allows shared routes for both roles', () => {
    expect(canAccessPath('operator', '/')).toBe(true)
    expect(canAccessPath('tenant', '/usage')).toBe(true)
  })

  it('gates operator-only routes', () => {
    expect(canAccessPath('operator', '/channels')).toBe(true)
    expect(canAccessPath('operator', '/audit')).toBe(true)
    expect(canAccessPath('tenant', '/channels')).toBe(false)
    expect(canAccessPath('tenant', '/models')).toBe(false)
    expect(canAccessPath('tenant', '/audit')).toBe(false)
  })

  it('gates tenant-only routes', () => {
    expect(canAccessPath('tenant', '/api-keys')).toBe(true)
    expect(canAccessPath('tenant', '/billing')).toBe(true)
    expect(canAccessPath('operator', '/billing')).toBe(false)
  })
})
