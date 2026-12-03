import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PriceInfo from './PriceInfo.vue'

it('shows both rates with two decimals', () => {
  const w = mount(PriceInfo, { props: { guest: { id: '1', name: 'A', rateSolarPerKWh: 0.1, rateGridPerKWh: 0.3, rateNightPerKWh: 0.25, priceSource: 'own' as const } } })
  expect(w.text()).toContain('0,10')
  expect(w.text()).toContain('0,30')
})

describe('PriceInfo night rate and EVCC price', () => {
  it('shows the night rate and no formula note when billed with EVCC prices', () => {
    const w = mount(PriceInfo, {
      props: { guest: { id: '1', name: 'A', rateSolarPerKWh: 0.1, rateGridPerKWh: 0.3, rateNightPerKWh: 0.22, priceSource: 'evcc' } },
    })
    expect(w.get('[data-testid="price-night"]').text()).toContain('Nachtstrom')
    expect(w.get('[data-testid="price-night"]').text()).toContain('0,22')
    expect(w.text()).not.toContain('Kosten =')
    expect(w.text()).not.toContain('EVCC')
  })
})
