import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import LiveCard from './LiveCard.vue'

describe('LiveCard', () => {
  it('fills the ring relative to the typical session', async () => {
    const live = { charging: true, since: '2026-12-05T18:00:00Z', kWh: 5, powerKW: 7.2, costEUR: 1.75 }
    const w = mount(LiveCard, { props: { load: async () => live, targetKWh: 20 } })
    await flushPromises()
    const ring = w.find('[data-testid="live-ring"]')
    const circ = Number(ring.attributes('stroke-dasharray'))
    expect(Number(ring.attributes('stroke-dashoffset'))).toBeCloseTo(circ * 0.75)
    expect(w.text()).toContain('7,2 kW')
    expect(w.text()).toContain('1,75\u00a0€')
    w.unmount()
  })

  it('stays hidden while not charging', async () => {
    const w = mount(LiveCard, { props: { load: async () => ({ charging: false, kWh: 0, powerKW: 0, costEUR: 0 }) } })
    await flushPromises()
    expect(w.find('[data-testid="live-card"]').exists()).toBe(false)
    w.unmount()
  })
})
