import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import OpenHero from './OpenHero.vue'
import type { SessionView } from '../lib/types'

const sess = (iso: string): SessionView => ({ created: iso, finished: iso, chargedKWh: 10, solarKWh: 5, gridKWh: 5, costEUR: 3 })

describe('OpenHero', () => {
  it('shows the open amount with period, count and energy', () => {
    const w = mount(OpenHero, {
      props: {
        data: { settlements: [], open: { since: '2026-12-01T00:00:00', chargedKWh: 20, solarKWh: 0, gridKWh: 0, amountEUR: 23.4 } },
        sessions: [sess('2026-11-20T10:00:00'), sess('2026-12-02T10:00:00'), sess('2026-12-03T10:00:00')],
      },
    })
    expect(w.find('[data-testid="open-amount"]').text()).toBe('23,40\u00a0€')
    expect(w.text()).toContain('seit 01.12.2026')
    expect(w.text()).toContain('2 Ladungen · 20,0 kWh')
  })

  it('says everything is paid', () => {
    const w = mount(OpenHero, {
      props: {
        data: {
          settlements: [{ id: 's', at: '2026-12-05T10:00:00', chargedKWh: 1, solarKWh: 0, gridKWh: 0, amountEUR: 21.75 }],
          open: { since: '2026-12-05T10:00:00', chargedKWh: 0, solarKWh: 0, gridKWh: 0, amountEUR: 0 },
        },
        sessions: [],
      },
    })
    expect(w.text()).toContain('✓ Alles bezahlt')
    expect(w.text()).toContain('05.12.2026: 21,75\u00a0€')
  })
})
