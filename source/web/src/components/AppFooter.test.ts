import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AppFooter from './AppFooter.vue'

describe('AppFooter', () => {
  afterEach(() => {
    delete window.__LADEGAST__
  })

  it('links to the GitHub repository', () => {
    const a = mount(AppFooter).find('a')
    expect(a.attributes('href')).toBe('https://github.com/chza26/ladegast-ha')
    expect(a.attributes('rel')).toContain('noopener')
  })

  it('shows the release number when the server provides one', () => {
    window.__LADEGAST__ = { version: '2026.12.1' }
    expect(mount(AppFooter).get('[data-testid="version"]').text()).toContain('Version 2026.12.1')
  })

  it('hides the version when unknown', () => {
    expect(mount(AppFooter).find('[data-testid="version"]').exists()).toBe(false)
  })
})
