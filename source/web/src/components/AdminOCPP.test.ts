import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminOCPP from './AdminOCPP.vue'
import * as api from '../lib/api'
import type { OCPPSettings, OCPPStatus } from '../lib/types'

vi.mock('../lib/api')

const flush = () => new Promise((r) => setTimeout(r, 0))

const settings: OCPPSettings = {
  enabled: true,
  device: 'charger',
  connectors: [1],
  gridPowerEntity: '',
  gridPowerExportPositive: false,
  nightStart: '22:00',
  nightEnd: '06:00',
}
const status: OCPPStatus = {
  available: true,
  status: { enabled: true, lastPoll: '2026-12-05T10:00:00Z', lastError: '', chargerStatus: 'Charging', lastIdTag: 'CARD-A', gridPowerKW: 1.5 },
  active: [{ connector: 1, idTag: 'CARD-A', guestName: 'Anna', since: '2026-12-05T09:00:00Z', kWh: 3, powerKW: 6 }],
  knownTags: ['CARD-A'],
}

beforeEach(() => vi.resetAllMocks())

describe('AdminOCPP', () => {
  it('shows status and the active session', async () => {
    vi.mocked(api.getOCPPSettings).mockResolvedValue(settings)
    vi.mocked(api.getOCPPStatus).mockResolvedValue(status)
    const w = mount(AdminOCPP)
    await flush()
    expect(w.find('[data-testid="ocpp-header-status"]').text()).toBe('lädt')
    expect(w.find('[data-testid="ocpp-status"]').text()).toContain('Anna')
    expect((w.find('#ocppDevice').element as HTMLInputElement).value).toBe('charger')
    w.unmount()
  })

  it('saves selected connectors and the grid sensor', async () => {
    vi.mocked(api.getOCPPSettings).mockResolvedValue(settings)
    vi.mocked(api.getOCPPStatus).mockResolvedValue(status)
    vi.mocked(api.updateOCPPSettings).mockResolvedValue(settings)
    const w = mount(AdminOCPP)
    await flush()
    await w.find('#ocppConn2').setValue(true)
    await w.find('#ocppGrid').setValue(' sensor.netz ')
    await w.find('form').trigger('submit')
    await flush()
    expect(api.updateOCPPSettings).toHaveBeenCalledWith({ ...settings, connectors: [1, 2], gridPowerEntity: 'sensor.netz' })
    expect(w.text()).toContain('Gespeichert.')
    w.unmount()
  })

  it('shows the recorder error in the header', async () => {
    vi.mocked(api.getOCPPSettings).mockResolvedValue(settings)
    vi.mocked(api.getOCPPStatus).mockResolvedValue({ ...status, active: [], status: { ...status.status, lastError: 'Sensor fehlt' } })
    const w = mount(AdminOCPP)
    await flush()
    expect(w.find('[data-testid="ocpp-header-status"]').text()).toBe('Fehler')
    expect(w.text()).toContain('Sensor fehlt')
    w.unmount()
  })

  it('stays hidden when the backend has no OCPP', async () => {
    vi.mocked(api.getOCPPSettings).mockRejectedValue(new Error('404'))
    const w = mount(AdminOCPP)
    await flush()
    expect(w.find('[data-testid="ocpp-settings"]').exists()).toBe(false)
    w.unmount()
  })
})
