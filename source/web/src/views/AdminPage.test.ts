import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import AdminPage from './AdminPage.vue'
import * as api from '../lib/api'
import type { Guest, Settlements } from '../lib/types'

vi.mock('../lib/api')

const guest = (id: string, name: string, extra: Partial<Guest> = {}): Guest => ({
  id,
  name,
  vehicleName: 'vehicle_1',
  rateSolarPerKWh: 0.1,
  rateGridPerKWh: 0.35,
  rateNightPerKWh: 0.25,
  priceSource: 'own',
  createdAt: '',
  linkRegeneratedAt: '',
  link: `http://x/l/${id}`,
  ...extra,
})
const billing = (open: number, settlements: Settlements['settlements'] = []): Settlements => ({
  settlements,
  open: { since: null, chargedKWh: open * 4, solarKWh: 0, gridKWh: open * 4, amountEUR: open },
  total: { chargedKWh: 100, costEUR: 30, paidEUR: 30 - open },
})

async function flush() {
  for (let i = 0; i < 4; i++) await new Promise((resolve) => setTimeout(resolve, 0))
}
const mountPage = () => mount(AdminPage, { attachTo: document.body, global: { stubs: { RouterLink: true } } })
const button = (w: ReturnType<typeof mount>, text: string) => {
  const b = w.findAll('button').find((x) => x.text() === text)
  if (!b) throw new Error(`button ${text} not found`)
  return b
}
async function goTo(w: ReturnType<typeof mount>, section: string) {
  window.location.hash = section
  window.dispatchEvent(new HashChangeEvent('hashchange'))
  await flush()
  void w
}

beforeEach(() => {
  vi.resetAllMocks()
  vi.stubGlobal('confirm', vi.fn(() => true))
  history.replaceState(null, '', '/admin')
  vi.mocked(api.viewAsSettlements).mockImplementation((id) => Promise.resolve(id === '1' ? billing(9.05) : billing(0)))
  vi.mocked(api.viewAsSessions).mockResolvedValue([])
  vi.mocked(api.viewAsLive).mockResolvedValue({ charging: false, kWh: 0, powerKW: 0 })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('AdminPage', () => {
  it('shows the login form when listGuests is unauthorized', async () => {
    vi.mocked(api.listGuests).mockRejectedValue(new Error('not authenticated'))
    const w = mountPage()
    await flush()
    expect(w.find('#username').exists()).toBe(true)
  })

  it('starts on the overview with wallbox state, to-dos and key figures', async () => {
    vi.mocked(api.listGuests).mockResolvedValue([guest('1', 'Henne'), guest('2', 'Ben')])
    vi.mocked(api.viewAsLive).mockImplementation((id) =>
      Promise.resolve(id === '1' ? { charging: false, waiting: true, nightStart: '22:00', kWh: 0, powerKW: 0 } : { charging: true, kWh: 3, powerKW: 7.2 }),
    )
    const w = mountPage()
    await flush()

    expect(w.get('[data-testid="sec-uebersicht"]').isVisible()).toBe(true)
    const now = w.get('[data-testid="wallbox-now"]').text()
    expect(now).toContain('Henne angemeldet · wartet auf Nachtstrom ab 22:00 Uhr')
    expect(now).toContain('Ben lädt · 7,2 kW')
    expect(w.find('[data-testid="all-done"]').exists()).toBe(true)
    expect(w.get('[data-testid="kpis"]').text().replace(/\u00a0/g, ' ')).toContain('9,05')
  })

  it('confirms a payment report from the to-do list', async () => {
    vi.mocked(api.listGuests).mockResolvedValue([guest('1', 'Henne', { paymentReport: { reportedAt: '2026-12-20T10:00:00Z', amountEUR: 9.05 } })])
    vi.mocked(api.createSettlement).mockResolvedValue(undefined as never)
    const w = mountPage()
    await flush()

    expect(w.find('[data-testid="all-done"]').exists()).toBe(false)
    expect(w.get('[data-testid="report-notice"]').text().replace(/\u00a0/g, ' ')).toContain('Henne hat 9,05 € als überwiesen gemeldet')
    await button(w, '✓ Eingang bestätigen').trigger('click')
    await flush()
    expect(api.createSettlement).toHaveBeenCalledWith('1', expect.any(String), 9.05)
  })

  it('lists guests compactly with their state and opens a guest page', async () => {
    vi.mocked(api.listGuests).mockResolvedValue([guest('1', 'Henne'), guest('2', 'Ben')])
    vi.mocked(api.viewAsLive).mockImplementation((id) => Promise.resolve(id === '2' ? { charging: true, kWh: 3, powerKW: 7.2 } : { charging: false, kWh: 0, powerKW: 0 }))
    const w = mountPage()
    await flush()
    await goTo(w, 'gaeste')

    const rows = w.findAll('[data-testid="guest-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text().replace(/\u00a0/g, ' ')).toContain('9,05 €')
    expect(rows[0].get('[data-testid="guest-state"]').text().replace(/\u00a0/g, ' ')).toBe('offen')
    expect(rows[1].get('[data-testid="guest-state"]').text().replace(/\u00a0/g, ' ')).toBe('bezahlt')
    expect(rows[1].find('[data-testid="charging-dot"]').exists()).toBe(true)
    expect(rows[1].text().replace(/\u00a0/g, ' ')).toContain('lädt gerade · 7,2 kW')

    await rows[0].trigger('click')
    await flush()
    expect(window.location.hash).toBe('#gast/1')
    const page = w.get('[data-testid="guest-page"]')
    expect(page.text().replace(/\u00a0/g, ' ')).toContain('Henne')
    expect(page.get('[data-testid="guest-open"]').text().replace(/\u00a0/g, ' ')).toContain('9,05 €')

    await page.get('[data-testid="seg-settings"]').trigger('click')
    expect((w.get('#edit-name').element as HTMLInputElement).value).toBe('Henne')

    await button(w, '‹ Gäste').trigger('click')
    await flush()
    expect(w.findAll('[data-testid="guest-row"]')).toHaveLength(2)
  })

  it('creates a guest and shows link and PIN', async () => {
    vi.mocked(api.listGuests).mockResolvedValueOnce([]).mockResolvedValue([guest('1', 'Bea')])
    vi.mocked(api.createGuest).mockResolvedValue({ id: '1', pin: '123456', link: 'http://x/l/1' })
    const w = mountPage()
    await flush()
    await goTo(w, 'gaeste')
    expect(w.text().replace(/\u00a0/g, ' ')).toContain('Noch keine Gäste angelegt.')

    await button(w, '+ Neuer Gast').trigger('click')
    await w.get('#name').setValue('Bea')
    await w.get('#vehicleName').setValue('vehicle_2')
    await w.get('form').trigger('submit.prevent')
    await flush()

    expect(w.text().replace(/\u00a0/g, ' ')).toContain('Bea')
    expect(w.text().replace(/\u00a0/g, ' ')).toContain('http://x/l/1')
    expect(w.text().replace(/\u00a0/g, ' ')).toContain('123456')
  })

  it('goes back to the list with the new link after regenerating', async () => {
    vi.mocked(api.listGuests).mockResolvedValueOnce([guest('1', 'Alex')]).mockResolvedValue([guest('2', 'Alex')])
    vi.mocked(api.regenerateLink).mockResolvedValue({ id: '2', link: 'http://x/l/2' })
    const w = mountPage()
    await flush()
    await goTo(w, 'gast/1')
    await w.get('[data-testid="seg-settings"]').trigger('click')
    await button(w, 'Link neu').trigger('click')
    await flush()

    expect(window.location.hash).toBe('#gaeste')
    expect(w.text().replace(/\u00a0/g, ' ')).toContain('Neuer Link:')
    expect(w.text().replace(/\u00a0/g, ' ')).toContain('http://x/l/2')
  })

  it('removes a deleted guest from the list', async () => {
    vi.mocked(api.listGuests).mockResolvedValue([guest('1', 'Alex'), guest('2', 'Bea')])
    vi.mocked(api.deleteGuest).mockResolvedValue(undefined)
    const w = mountPage()
    await flush()
    await goTo(w, 'gast/1')
    await w.get('[data-testid="seg-settings"]').trigger('click')
    await button(w, 'Löschen').trigger('click')
    await flush()

    expect(window.location.hash).toBe('#gaeste')
    expect(w.text().replace(/\u00a0/g, ' ')).toContain('Alex wurde gelöscht.')
    expect(w.findAll('[data-testid="guest-row"]').map((r) => r.text().replace(/\u00a0/g, ' ').replace(/\u00a0/g, ' '))).toEqual([expect.stringContaining('Bea')])
  })

  it('shows open amounts and received payments on Zahlungen', async () => {
    vi.mocked(api.listGuests).mockResolvedValue([guest('1', 'Henne'), guest('2', 'Ben')])
    vi.mocked(api.viewAsSettlements).mockImplementation((id) =>
      Promise.resolve(
        id === '1'
          ? billing(9.05, [{ id: 's1', at: '2026-12-03T10:00:00Z', chargedKWh: 1243, solarKWh: 0, gridKWh: 0, amountEUR: 283.92 }])
          : billing(0, [{ id: 's2', at: '2026-10-12T10:00:00Z', chargedKWh: 50, solarKWh: 0, gridKWh: 0, amountEUR: 15.9, dueEUR: 15.9, paidEUR: 20 }]),
      ),
    )
    const w = mountPage()
    await flush()
    await goTo(w, 'zahlungen')

    const open = w.findAll('[data-testid="open-row"]')
    expect(open).toHaveLength(1)
    expect(open[0].text().replace(/\u00a0/g, ' ')).toContain('Henne')
    const rec = w.findAll('[data-testid="received-row"]')
    expect(rec.map((r) => r.text().replace(/\u00a0/g, ' ').replace(/\u00a0/g, ' '))).toEqual([expect.stringContaining('283,92 €'), expect.stringContaining('+4,10 € Guthaben')])
  })

  it('keeps settings mounted and lists a stale backup as a to-do', async () => {
    vi.mocked(api.listGuests).mockResolvedValue([])
    vi.mocked(api.listBackups).mockResolvedValue({ enabled: true, dir: '/b', items: [], now: '2026-12-23T10:00:00Z' })
    const w = mountPage()
    await flush()

    expect(w.find('[data-testid="settings-tab"]').exists()).toBe(true)
    expect(w.get('[data-testid="settings-tab"]').isVisible()).toBe(false)
    expect(w.find('[data-testid="backup-warning"]').exists()).toBe(true)
    await button(w, 'Zu den Sicherungen').trigger('click')
    await flush()
    expect(w.get('[data-testid="settings-tab"]').isVisible()).toBe(true)
  })
})
