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

  it('leaves out the cost when it is not known yet (EVCC price)', async () => {
    const w = mount(LiveCard, { props: { load: async () => ({ charging: true, since: '2026-12-05T18:00:00Z', kWh: 2, powerKW: 7 }) } })
    await new Promise((r) => setTimeout(r, 0))
    expect(w.find('[data-testid="live-card"]').exists()).toBe(true)
    expect(w.find('[data-testid="live-cost"]').exists()).toBe(false)
    w.unmount()
  })

  it('shows "angemeldet, wartet" with the night tariff hint', async () => {
    const w = mount(LiveCard, {
      props: { load: async () => ({ charging: true, waiting: true, since: '2026-12-23T17:05:00', kWh: 0, powerKW: 0, nightStart: '22:00' }) },
    })
    await new Promise((r) => setTimeout(r, 0))
    const card = w.find('[data-testid="live-waiting"]')
    expect(card.text()).toContain('Angemeldet – wartet auf Ladebeginn')
    expect(card.text()).toContain('Karte wurde erkannt (17:05 Uhr)')
    expect(card.text()).toContain('Nachtstrom ab 22:00 Uhr')
    expect(w.find('[data-testid="live-card"]').exists()).toBe(false)
    expect(w.find('[data-testid="live-waiting-so-far"]').exists()).toBe(false)
    w.unmount()
  })

  it('explains when the car takes no power', async () => {
    const w = mount(LiveCard, { props: { load: async () => ({ charging: true, waiting: true, reason: 'car', kWh: 12.4, powerKW: 0, costEUR: 3.1 }) } })
    await new Promise((r) => setTimeout(r, 0))
    const card = w.find('[data-testid="live-waiting"]')
    expect(card.text()).toContain('Auto lädt gerade nicht')
    expect(card.text()).toContain('Akku ist voll')
    expect(w.find('[data-testid="live-waiting-so-far"]').text()).toContain('12,4 kWh · 3,10')
    w.unmount()
  })
})
