import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SessionList from './SessionList.vue'
import type { SessionView, Settlement } from '../lib/types'

const s = (iso: string, solar: number, grid: number, night = 0, cost = 1): SessionView => ({
  created: iso, finished: iso, chargedKWh: solar + grid, solarKWh: solar, gridKWh: grid, nightKWh: night, costEUR: cost,
})
const settlement = (iso: string, amount: number): Settlement => ({ id: iso, at: iso, chargedKWh: 1, solarKWh: 0, gridKWh: 0, amountEUR: amount })

describe('SessionList', () => {
  it('groups by month, newest month open, older months collapsed with totals', async () => {
    const w = mount(SessionList, {
      props: { sessions: [s('2026-12-03T18:00:00', 4, 4, 2, 2.4), s('2026-11-10T18:00:00', 0, 10, 0, 3.5), s('2026-11-20T18:00:00', 5, 0, 0, 0.5)] },
    })
    const months = w.findAll('[data-testid="month"]')
    expect(months.map((m) => m.find('button').text())).toEqual([
      expect.stringContaining('Dezember 2026'),
      expect.stringContaining('November 2026'),
    ])
    expect(months[1].find('[data-testid="month-total"]').text()).toBe('4,00\u00a0€')
    expect(w.findAll('[data-testid="session"]')).toHaveLength(1) // November collapsed
    await months[1].find('button').trigger('click')
    expect(w.findAll('[data-testid="session"]')).toHaveLength(3)
  })

  it('splits the bar into solar, grid and night', () => {
    const w = mount(SessionList, { props: { sessions: [s('2026-12-03T18:00:00', 4, 6, 2)] } })
    const parts = w.find('[data-testid="split-bar"]').findAll('div')
    expect(parts.map((p) => p.attributes('style'))).toEqual(['width: 40%;', 'width: 40%;', 'width: 20%;'])
    expect(w.text()).toContain('Nacht 2,0 kWh')
  })

  it('marks months as paid, partly paid or open', async () => {
    const w = mount(SessionList, {
      props: {
        sessions: [s('2026-10-05T10:00:00', 1, 1), s('2026-11-05T10:00:00', 1, 1), s('2026-11-25T10:00:00', 1, 1), s('2026-12-02T10:00:00', 1, 1)],
        allSettlements: [settlement('2026-11-15T10:00:00', 5)],
      },
    })
    expect(w.findAll('[data-testid="month-state"]').map((x) => x.text())).toEqual(['offen', 'teilweise bezahlt', '✓ bezahlt'])
  })

  it('shows settlements between sessions and an empty state', () => {
    const w = mount(SessionList, { props: { sessions: [], settlements: [settlement('2026-12-01T10:00:00', 21.75)] } })
    expect(w.find('[data-testid="settlement-row"]').text()).toContain('21,75')
    expect(mount(SessionList, { props: { sessions: [] } }).text()).toContain('Keine Ladevorgänge')
  })

  it('marks manual and corrected sessions', () => {
    const w = mount(SessionList, {
      props: { sessions: [{ ...s('2026-12-03T18:00:00', 0, 5), manual: true }, { ...s('2026-12-02T18:00:00', 1, 4), corrected: true }] },
    })
    expect(w.find('[data-testid="manual"]').text()).toContain('nachgetragen')
    expect(w.find('[data-testid="corrected"]').text()).toContain('korrigiert')
    expect(w.text()).toContain('Pauschalpreis')
  })
})

