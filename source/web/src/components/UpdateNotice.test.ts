import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import UpdateNotice from './UpdateNotice.vue'

const log = '## 2026.12.8\n- Neu A\n\n## 2026.12.7\n- Alt\n'

beforeEach(() => localStorage.clear())

describe('UpdateNotice', () => {
  it('shows a newer version and hides it per version when dismissed', async () => {
    const w = mount(UpdateNotice, { props: { current: '2026.12.7', fetchText: async () => log } })
    await flushPromises()
    expect(w.text()).toContain('Version 2026.12.8 ist verfügbar')
    expect(w.text()).toContain('Neu A')
    await w.find('button[aria-label="Hinweis ausblenden"]').trigger('click')
    expect(w.find('[data-testid="update-notice"]').exists()).toBe(false)
    const again = mount(UpdateNotice, { props: { current: '2026.12.7', fetchText: async () => log } })
    await flushPromises()
    expect(again.find('[data-testid="update-notice"]').exists()).toBe(false)
  })

  it('stays hidden when up to date or offline', async () => {
    const w = mount(UpdateNotice, { props: { current: '2026.12.8', fetchText: async () => log } })
    const off = mount(UpdateNotice, { props: { current: '2026.12.7', fetchText: async () => Promise.reject(new Error('offline')) } })
    await flushPromises()
    expect(w.find('[data-testid="update-notice"]').exists()).toBe(false)
    expect(off.find('[data-testid="update-notice"]').exists()).toBe(false)
  })
})
