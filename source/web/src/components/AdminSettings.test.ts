import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminSettings from './AdminSettings.vue'
import * as api from '../lib/api'

vi.mock('../lib/api')

const flush = () => new Promise((r) => setTimeout(r, 0))

const base = { batteryMinSoc: 80, influx: { url: 'http://i:8086', org: 'o', bucket: 'b', measurement: '', field: '', tokenSet: true } }

beforeEach(() => vi.resetAllMocks())

describe('AdminSettings', () => {
  it('loads settings and never shows the token', async () => {
    vi.mocked(api.getSettings).mockResolvedValue(base)
    const w = mount(AdminSettings)
    await flush()
    expect((w.find('#batteryMinSoc').element as HTMLInputElement).value).toBe('80')
    expect((w.find('#influxUrl').element as HTMLInputElement).value).toBe('http://i:8086')
    expect((w.find('#influxToken').element as HTMLInputElement).value).toBe('')
  })

  it('saves; empty token is omitted so the stored one is kept', async () => {
    vi.mocked(api.getSettings).mockResolvedValue(base)
    vi.mocked(api.updateSettings).mockResolvedValue(base)
    const w = mount(AdminSettings)
    await flush()
    await w.find('#batteryMinSoc').setValue(70)
    await w.find('form').trigger('submit')
    await flush()
    expect(api.updateSettings).toHaveBeenCalledWith({
      batteryMinSoc: 70,
      influx: { url: 'http://i:8086', org: 'o', bucket: 'b', measurement: '', field: '', token: undefined },
    })
    expect(w.text()).toContain('Gespeichert')
  })

  it('shows the server error', async () => {
    vi.mocked(api.getSettings).mockResolvedValue(base)
    vi.mocked(api.updateSettings).mockRejectedValue(new Error('InfluxDB-Abfrage fehlgeschlagen.'))
    const w = mount(AdminSettings)
    await flush()
    await w.find('form').trigger('submit')
    await flush()
    expect(w.find('[role="alert"]').text()).toContain('InfluxDB-Abfrage')
  })

  it('is collapsed by default and shows the status in the header', async () => {
    vi.mocked(api.getSettings).mockResolvedValue(base)
    const w = mount(AdminSettings)
    await flush()
    const details = w.get('[data-testid="battery-settings"]').element as HTMLDetailsElement
    expect(details.tagName).toBe('DETAILS')
    expect(details.open).toBe(false)
    expect(w.get('[data-testid="battery-status"]').text()).toBe('aktiv: 80 %')
  })
})
