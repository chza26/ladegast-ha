import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import * as api from '../lib/api'
import AdminGuestCard from './AdminGuestCard.vue'

vi.mock('../lib/api')

const guest = {
  id: '1', name: 'Alex', vehicleName: 'vehicle_1', rateSolarPerKWh: 0.1, rateGridPerKWh: 0.35, rateNightPerKWh: 0.25, priceSource: 'own' as const,
  createdAt: '', linkRegeneratedAt: '', link: 'http://x/l/1',
}

function mountRow() {
  return mount(AdminGuestCard, {
    props: { guest },
    attachTo: document.body,
    global: { stubs: { RouterLink: true, AdminSettlements: true } },
  })
}

describe('AdminGuestCard', () => {
  it('shows a read-only summary without edit inputs', () => {
    const w = mountRow()
    expect(w.text()).toContain('Alex')
    expect(w.text()).toContain('vehicle_1')
    expect(w.text()).toContain('0,35')
    expect(w.find('input').exists()).toBe(false)
    w.unmount()
  })

  it('opens the edit dialog on click and closes it again', async () => {
    const w = mountRow()
    await w.find('button[aria-label="Alex bearbeiten"]').trigger('click')
    expect(document.body.querySelector('[role="dialog"]')).not.toBeNull()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await w.vm.$nextTick()
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    w.unmount()
  })

  it('shows the open amount and marks it paid with the transferred amount', async () => {
    const open = { since: '', chargedKWh: 3, solarKWh: 0, gridKWh: 0, amountEUR: 12.5 }
    vi.mocked(api.viewAsSettlements)
      .mockResolvedValueOnce({ settlements: [], open })
      .mockResolvedValueOnce({ settlements: [{ id: 's1', at: '2026-12-05T10:00:00Z', chargedKWh: 3, solarKWh: 0, gridKWh: 0, amountEUR: 12.5 }], open: { ...open, amountEUR: 0 } })
    vi.mocked(api.createSettlement).mockResolvedValue({ id: 's1', at: '2026-12-05T10:00:00Z' })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const w = mountRow()
    await flushPromises()
    expect(w.find('[data-testid="open-amount"]').text()).toContain('12,50')
    await w.find('button[aria-label="Alex: offenen Betrag als bezahlt markieren"]').trigger('click')
    await w.find('input[aria-label="Überwiesener Betrag"]').setValue('12,00')
    expect(w.text()).toContain('0,50')
    await w.find('[data-testid="pay-form"]').trigger('submit')
    await flushPromises()
    expect(api.createSettlement).toHaveBeenCalledWith('1', expect.any(String), 12)
    expect(w.find('[data-testid="open-amount"]').text()).toContain('bezahlt am 05.12.26')
    expect(document.body.querySelector('[role="dialog"]')).toBeNull() // click did not open the dialog
    w.unmount()
  })

  it('confirms or rejects a reported transfer', async () => {
    const open = { since: '', chargedKWh: 3, solarKWh: 0, gridKWh: 0, amountEUR: 16.92 }
    const report = { reportedAt: '2026-12-22T10:00:00Z', amountEUR: 16.92 }
    vi.mocked(api.viewAsSettlements).mockResolvedValue({ settlements: [], open, paymentReport: report })
    vi.mocked(api.createSettlement).mockResolvedValue({ id: 's1', at: '' })
    vi.mocked(api.rejectPaymentReport).mockResolvedValue(undefined)
    const w = mountRow()
    await flushPromises()
    const box = w.find('[data-testid="payment-report"]')
    expect(box.text()).toContain('16,92')
    expect(box.text()).toContain('gemeldet am 22.12.')
    expect(w.find('button[aria-label="Alex: offenen Betrag als bezahlt markieren"]').exists()).toBe(false)
    await w.find('[data-testid="confirm-report"]').trigger('click')
    await flushPromises()
    expect(api.createSettlement).toHaveBeenCalledWith('1', expect.any(String), 16.92)
    expect(w.emitted('changed')).toHaveLength(1)
    await w.find('[data-testid="reject-report"]').trigger('click')
    await flushPromises()
    expect(api.rejectPaymentReport).toHaveBeenCalledWith('1')
    w.unmount()
  })
})
