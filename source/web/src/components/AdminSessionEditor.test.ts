import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminSessionEditor from './AdminSessionEditor.vue'
import * as api from '../lib/api'
import type { Guest, SessionView } from '../lib/types'

vi.mock('../lib/api')

const guest = { id: 'g1', name: 'Anna', rateGridPerKWh: 0.35 } as Guest
const s = (created: string, extra: Partial<SessionView> = {}): SessionView => ({
  created, finished: created, chargedKWh: 5, solarKWh: 0, gridKWh: 5, costEUR: 1.75, key: `ocpp:${created}`, ...extra,
})

beforeEach(() => {
  vi.resetAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  vi.mocked(api.viewAsSettlements).mockResolvedValue({
    settlements: [], open: { since: '2026-12-01T00:00:00Z', chargedKWh: 0, solarKWh: 0, gridKWh: 0, amountEUR: 0 },
  })
  vi.mocked(api.createAdjustment).mockResolvedValue({ id: 'a1' })
  vi.mocked(api.deleteAdjustment).mockResolvedValue(undefined)
})

describe('AdminSessionEditor', () => {
  it('lists only sessions after the last settlement', async () => {
    vi.mocked(api.listGuestSessionsAdmin).mockResolvedValue([s('2026-12-05T18:00:00Z'), s('2026-11-20T18:00:00Z')])
    const w = mount(AdminSessionEditor, { props: { guest } })
    await flushPromises()
    expect(w.findAll('[data-testid="editable-session"]')).toHaveLength(1)
    expect(w.text()).toContain('bereits abgerechnet')
  })

  it('adds a session with a suggested price that can be overwritten', async () => {
    vi.mocked(api.listGuestSessionsAdmin).mockResolvedValue([])
    const changed = vi.fn()
    const w = mount(AdminSessionEditor, { props: { guest, onChanged: changed } })
    await flushPromises()
    await w.findAll('button').find((b) => b.text().includes('Ladung nachtragen'))!.trigger('click')
    await w.find('#draft-kwh').setValue('10')
    expect((w.find('#draft-price').element as HTMLInputElement).value).toBe('3.50')
    await w.find('#draft-price').setValue('4,20')
    await w.find('#draft-price').trigger('input')
    await w.find('#draft-note').setValue(' Wallbox offline ')
    await w.find('[data-testid="session-draft"]').trigger('submit')
    await flushPromises()
    expect(api.createAdjustment).toHaveBeenCalledWith('g1', { kind: 'add', start: expect.any(String), kWh: 10, priceEUR: 4.2, note: 'Wallbox offline' })
    expect(changed).toHaveBeenCalled()
  })

  it('corrects, hides and reverts sessions', async () => {
    vi.mocked(api.listGuestSessionsAdmin).mockResolvedValue([
      s('2026-12-05T18:00:00Z'),
      s('2026-12-06T18:00:00Z', { corrected: true, adjustmentId: 'adj1', note: 'Zähler' }),
    ])
    const w = mount(AdminSessionEditor, { props: { guest } })
    await flushPromises()
    expect(w.text()).toContain('Zähler')
    await w.findAll('button[aria-label^="Ladung vom"]')[1].trigger('click')
    await w.find('#draft-kwh').setValue('6')
    await w.find('[data-testid="session-draft"]').trigger('submit')
    await flushPromises()
    expect(api.createAdjustment).toHaveBeenCalledWith('g1', { kind: 'edit', target: 'ocpp:2026-12-06T18:00:00Z', kWh: 6, priceEUR: 1.75, note: 'Zähler' })
    await w.findAll('button').find((b) => b.text() === 'Ausblenden')!.trigger('click')
    await flushPromises()
    expect(api.createAdjustment).toHaveBeenLastCalledWith('g1', { kind: 'hide', target: 'ocpp:2026-12-05T18:00:00Z' })
    await w.findAll('button').find((b) => b.text() === 'Zurücksetzen')!.trigger('click')
    await flushPromises()
    expect(api.deleteAdjustment).toHaveBeenCalledWith('g1', 'adj1')
  })
})
