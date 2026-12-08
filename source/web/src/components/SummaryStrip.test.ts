import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SummaryStrip from './SummaryStrip.vue'

const sum = (kwh: number, eur: number) => ({ chargedKWh: kwh, solarKWh: kwh / 2, gridKWh: kwh / 2, costEUR: eur })

describe('SummaryStrip', () => {
  it('shows all periods in one row', () => {
    const w = mount(SummaryStrip, { props: { items: [{ title: 'Woche', summary: sum(27.4, 8.46) }, { title: 'Jahr', summary: sum(151.4, 44.31) }] } })
    expect(w.text()).toContain('Woche')
    expect(w.text()).toContain('27,4kWh')
    expect(w.text()).toContain('44,31')
    expect(w.find('[title="davon 50 % Sonne"]').exists()).toBe(true)
  })
})
