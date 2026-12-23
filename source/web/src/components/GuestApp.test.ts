import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import GuestApp from './GuestApp.vue'
import { clearSessionCache } from '../lib/sessionCache'
import type { SessionView, Settlements } from '../lib/types'

const guest = { id: 'g', name: 'Henne', rateSolarPerKWh: 0.1, rateGridPerKWh: 0.3, rateNightPerKWh: 0.2, priceSource: 'own' as const }

const now = new Date()
const iso = (daysAgo: number, h = 10) => {
  const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() - daysAgo, h)
  return d.toISOString()
}
const sessions: SessionView[] = [
  { created: iso(0, 1), finished: iso(0, 3), chargedKWh: 10, solarKWh: 0, gridKWh: 10, nightKWh: 10, costEUR: 2 },
  { created: iso(40), finished: iso(40, 14), chargedKWh: 20, solarKWh: 10, gridKWh: 10, costEUR: 4 },
  { created: iso(80), finished: iso(80, 14), chargedKWh: 5, solarKWh: 0, gridKWh: 5, costEUR: 1.5 },
  { created: iso(90), finished: iso(90, 14), chargedKWh: 5, solarKWh: 0, gridKWh: 5, costEUR: 1.5 },
]
const settlements: Settlements = {
  settlements: [{ id: 's1', at: iso(30), chargedKWh: 30, solarKWh: 10, gridKWh: 20, amountEUR: 7, dueEUR: 7, paidEUR: 7 }],
  open: { since: iso(30), chargedKWh: 10, solarKWh: 0, gridKWh: 10, amountEUR: 2 },
  total: { chargedKWh: 40, costEUR: 9, paidEUR: 7 },
}

const flush = () => new Promise((r) => setTimeout(r, 0))

function mountApp(extra: Record<string, unknown> = {}) {
  return mount(GuestApp, {
    props: {
      guest,
      cacheKey: `test:${Math.random()}`,
      loadSessions: () => Promise.resolve(sessions),
      loadSettlements: () => Promise.resolve(settlements),
      ...extra,
    },
    attachTo: document.body,
  })
}

describe('GuestApp', () => {
  beforeEach(() => {
    clearSessionCache()
    history.replaceState(null, '', '/')
  })

  it('starts on Start with open amount, month line and the last three sessions', async () => {
    const w = mountApp()
    await flush()
    const start = w.get('[data-testid="tab-start"]')
    expect(start.isVisible()).toBe(true)
    expect(start.findAll('[data-testid="session"]')).toHaveLength(3)
    expect(start.get('[data-testid="month-line"]').text()).toContain('10,0 kWh')
    expect(w.get('[data-testid="tab-ladungen"]').isVisible()).toBe(false)
  })

  it('switches tabs with the bottom bar and remembers it in the URL', async () => {
    const w = mountApp()
    await flush()
    await w.get('[data-testid="tab-abrechnungen-button"]').trigger('click')
    expect(w.get('[data-testid="tab-abrechnungen"]').isVisible()).toBe(true)
    expect(window.location.hash).toBe('#abrechnungen')
    expect(w.get('[data-testid="totals"]').text()).toContain('40,0 kWh')
    const periods = w.findAll('[data-testid="period"]')
    expect(periods).toHaveLength(1)
    expect(periods[0].text()).toContain('3 Ladungen')
    expect(periods[0].text()).toContain('bezahlt ✓')
  })

  it('shows a year with monthly totals and pages back', async () => {
    const w = mountApp()
    await flush()
    await w.get('[data-testid="tab-ladungen-button"]').trigger('click')
    const ladungen = w.get('[data-testid="tab-ladungen"]')
    expect(ladungen.findAll('[data-testid="session"]')).toHaveLength(1)
    await ladungen.findAll('[role="radio"]')[1].trigger('click')
    expect(ladungen.get('[data-testid="range-label"]').text()).toBe(String(now.getFullYear()))
    await ladungen.get('[aria-label="Zurück"]').trigger('click')
    expect(ladungen.get('[data-testid="range-label"]').text()).toBe(String(now.getFullYear() - 1))
  })

  it('shows prices and logout on Info only when logout is given', async () => {
    let out = 0
    const w = mountApp({ logout: () => out++ })
    await flush()
    await w.get('[data-testid="tab-info-button"]').trigger('click')
    expect(w.get('[data-testid="price-info"]').text()).toContain('Nachtstrom')
    await w.findAll('button').find((b) => b.text() === 'Abmelden')!.trigger('click')
    expect(out).toBe(1)

    const admin = mountApp()
    await flush()
    expect(admin.findAll('button').some((b) => b.text() === 'Abmelden')).toBe(false)
  })
})
