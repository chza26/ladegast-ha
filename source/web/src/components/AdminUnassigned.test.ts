import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminUnassigned from './AdminUnassigned.vue'
import * as api from '../lib/api'
import type { Guest, OCPPSession } from '../lib/types'

vi.mock('../lib/api')

const flush = () => new Promise((r) => setTimeout(r, 0))
const session: OCPPSession = {
  id: 's1', connector: 1, txId: '7', idTag: 'CARD-X', guestId: '', guestName: '',
  start: '2026-12-01T18:00:00Z', end: '2026-12-01T20:00:00Z', kWh: 12.5, solarKWh: 0, gridNightKWh: 0,
}
const guests = [{ id: 'g1', name: 'Anna' }] as Guest[]

beforeEach(() => vi.resetAllMocks())

describe('AdminUnassigned', () => {
  it('lists unassigned sessions and assigns one', async () => {
    vi.mocked(api.listOCPPSessions).mockResolvedValue([session])
    vi.mocked(api.assignOCPPSession).mockResolvedValue(undefined as never)
    const w = mount(AdminUnassigned, { props: { guests } })
    await flush()
    expect(api.listOCPPSessions).toHaveBeenCalledWith(true)
    expect(w.text()).toContain('Karte CARD-X')
    await w.find('select').setValue('g1')
    await flush()
    expect(api.assignOCPPSession).toHaveBeenCalledWith('s1', 'g1')
    expect(w.emitted('assigned')).toHaveLength(1)
    expect(w.find('[data-testid="unassigned"]').exists()).toBe(false)
  })

  it('is hidden without unassigned sessions', async () => {
    vi.mocked(api.listOCPPSessions).mockResolvedValue([])
    const w = mount(AdminUnassigned, { props: { guests } })
    await flush()
    expect(w.find('[data-testid="unassigned"]').exists()).toBe(false)
  })
})
