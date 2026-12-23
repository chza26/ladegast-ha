import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SessionRows from './SessionRows.vue'

const s = (created: string, kWh: number, solar: number, night = 0, extra = {}) => ({
  created,
  finished: created.replace('T10', 'T12'),
  chargedKWh: kWh,
  solarKWh: solar,
  gridKWh: kWh - solar,
  nightKWh: night,
  costEUR: kWh * 0.2,
  ...extra,
})

describe('SessionRows', () => {
  it('sorts newest first, limits and names the energy source', () => {
    const w = mount(SessionRows, {
      props: {
        sessions: [
          s('2026-12-01T10:00:00', 10, 8),
          s('2026-12-03T10:00:00', 10, 0, 9),
          s('2026-12-02T10:00:00', 10, 0),
          s('2026-12-04T10:00:00', 5, 0, 0, { manual: true }),
        ],
        limit: 3,
      },
    })
    const rows = w.findAll('[data-testid="session"]')
    expect(rows).toHaveLength(3)
    expect(rows.map((r) => r.get('[data-testid="source"]').text())).toEqual(['Pauschalpreis', '🌙 Nacht', 'Netz'])
    expect(rows[0].find('[data-testid="manual"]').exists()).toBe(true)
  })

  it('shows the solar share and running sessions', () => {
    const w = mount(SessionRows, { props: { sessions: [s('2026-12-01T10:00:00', 10, 8, 0, { running: true })] } })
    expect(w.get('[data-testid="source"]').text()).toBe('☀ 80 %')
    expect(w.text()).toContain('ab ')
    expect(w.find('[data-testid="running"]').exists()).toBe(true)
  })

  it('says so when there is nothing', () => {
    expect(mount(SessionRows, { props: { sessions: [] } }).text()).toContain('Keine Ladungen')
  })
})
