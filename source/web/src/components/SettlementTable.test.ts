import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SettlementTable from './SettlementTable.vue'

describe('SettlementTable', () => {
  it('lists cost and paid per settlement, totals and what is still open', () => {
    const data = {
      settlements: [{ id: 'a', at: '2026-10-06T20:00:00Z', chargedKWh: 178, solarKWh: 100, gridKWh: 78, amountEUR: 49.35, dueEUR: 49.35, paidEUR: 49 }],
      open: { since: '2026-10-06T20:00:00Z', chargedKWh: 99.8, solarKWh: 0, gridKWh: 0, amountEUR: 31.13, periodEUR: 30.78, carryEUR: 0.35 },
      total: { chargedKWh: 277.8, costEUR: 80.13, paidEUR: 49 },
    }
    const w = mount(SettlementTable, { props: { data } })
    expect(w.find('[data-testid="open-row"]').text()).toContain('30,78')
    expect(w.find('tbody tr:nth-child(2)').text()).toContain('49,00')
    expect(w.find('[data-testid="grand-total"]').text()).toContain('80,13')
    expect(w.find('[data-testid="grand-total"]').text()).toContain('277,8')
    expect(w.find('[data-testid="balance"]').text()).toContain('Noch offen')
    expect(w.find('[data-testid="balance"]').text()).toContain('31,13')
  })

  it('shows credit and the solar/grid split', () => {
    const data = {
      settlements: [{ id: 'a', at: '2026-10-06T20:00:00Z', chargedKWh: 10, solarKWh: 6, gridKWh: 4, amountEUR: 2, paidEUR: 5 }],
      open: { since: null, chargedKWh: 0, solarKWh: 0, gridKWh: 0, amountEUR: -3, periodEUR: 0, carryEUR: -3 },
    }
    const w = mount(SettlementTable, { props: { data } })
    const split = w.find('tbody tr:nth-child(2) [data-testid="split"]')
    expect(split.text()).toContain('6,0')
    expect(split.find('[data-icon="sun"]').exists()).toBe(true)
    expect(w.find('[data-testid="balance"]').text()).toContain('Guthaben')
    expect(w.find('[data-testid="balance"]').text()).toContain('3,00')
  })
})
