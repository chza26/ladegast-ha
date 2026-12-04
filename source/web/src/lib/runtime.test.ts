import { afterEach, describe, expect, it } from 'vitest'
import { apiUrl, runtime } from './runtime'

describe('runtime', () => {
  afterEach(() => {
    delete window.__LADEGAST__
  })

  it('defaults to root without injected config', () => {
    expect(runtime()).toEqual({ base: '/', ingress: false, version: '' })
    expect(apiUrl('/admin/guests')).toBe('/admin/guests')
  })

  it('prefixes API paths with the ingress base', () => {
    window.__LADEGAST__ = { base: '/api/hassio_ingress/abc/', ingress: true }
    expect(runtime().ingress).toBe(true)
    expect(apiUrl('/admin/guests')).toBe('/api/hassio_ingress/abc/admin/guests')
    expect(apiUrl('relative')).toBe('relative')
  })
})
