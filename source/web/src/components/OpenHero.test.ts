import { mount } from '@vue/test-utils'
import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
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

  it('shows a carry-over and a credit', () => {
    const base = { since: '2026-12-01T00:00:00', chargedKWh: 5, solarKWh: 0, gridKWh: 0 }
    const owed = mount(OpenHero, { props: { data: { settlements: [], open: { ...base, amountEUR: 2.27, periodEUR: 1.5, carryEUR: 0.77 } }, sessions: [] } })
    expect(owed.find('[data-testid="carry"]').text()).toContain('0,77')
    const credit = mount(OpenHero, { props: { data: { settlements: [], open: { ...base, amountEUR: -4.23, periodEUR: 0, carryEUR: -4.23 } }, sessions: [] } })
    expect(credit.find('[data-testid="credit-amount"]').text()).toContain('4,23')
  })

  const owed = { settlements: [], open: { since: '2026-12-01T00:00:00', chargedKWh: 20, solarKWh: 0, gridKWh: 0, amountEUR: 16.92 } }

  it('reports a transfer after confirmation', async () => {
    const payment = { report: vi.fn().mockResolvedValue({}), withdraw: vi.fn() }
    const w = mount(OpenHero, { props: { data: owed, sessions: [], payment }, attachTo: document.body })
    await w.find('[data-testid="report-payment"]').trigger('click')
    const dialog = document.body.querySelector('[data-testid="report-dialog"]')!
    expect(dialog.textContent).toContain('16,92')
    ;(document.body.querySelector('[data-testid="report-confirm"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(payment.report).toHaveBeenCalled()
    expect(w.emitted('changed')).toHaveLength(1)
    expect(document.body.querySelector('[data-testid="report-dialog"]')).toBeNull()
    w.unmount()
  })

  it('shows a pending report with withdraw, and no button', async () => {
    const payment = { report: vi.fn(), withdraw: vi.fn().mockResolvedValue(undefined) }
    const data = { ...owed, paymentReport: { reportedAt: '2026-12-22T10:00:00', amountEUR: 16.92 } }
    const w = mount(OpenHero, { props: { data, sessions: [], payment } })
    expect(w.find('[data-testid="payment-pending"]').text()).toContain('gemeldet am 22.12.')
    expect(w.find('[data-testid="report-payment"]').exists()).toBe(false)
    await w.find('[data-testid="payment-pending"] button').trigger('click')
    await flushPromises()
    expect(payment.withdraw).toHaveBeenCalled()
  })

  it('shows a rejected report and offers to report again', () => {
    const payment = { report: vi.fn(), withdraw: vi.fn() }
    const data = { ...owed, paymentReport: { reportedAt: '2026-12-20T10:00:00', amountEUR: 16.92, rejectedAt: '2026-12-21T10:00:00' } }
    const w = mount(OpenHero, { props: { data, sessions: [], payment } })
    expect(w.find('[data-testid="payment-rejected"]').text()).toContain('noch nicht angekommen')
    expect(w.find('[data-testid="report-payment"]').text()).toContain('Erneut melden')
  })

  it('has no button without payment actions (admin view)', () => {
    const w = mount(OpenHero, { props: { data: owed, sessions: [] } })
    expect(w.find('[data-testid="report-payment"]').exists()).toBe(false)
  })
})
