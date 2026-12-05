import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import AdminGuestForm from './AdminGuestForm.vue'
import * as api from '../lib/api'

vi.mock('../lib/api')

describe('AdminGuestForm', () => {
  it('creates a guest and emits the result', async () => {
    const created = { id: '1', pin: '123456', link: 'http://x/l/1' }
    vi.mocked(api.createGuest).mockResolvedValue(created)

    const wrapper = mount(AdminGuestForm)
    await wrapper.find('#name').setValue('Alex')
    await wrapper.find('#vehicleName').setValue('vehicle_1')
    await wrapper.find('#rateSolar').setValue('0.1')
    await wrapper.find('#rateGrid').setValue('0.35')
    await wrapper.find('form').trigger('submit.prevent')
    await flushMicrotasks()

    expect(api.createGuest).toHaveBeenCalledWith({
      name: 'Alex',
      vehicleName: 'vehicle_1',
      rateSolarPerKWh: 0.1,
      rateGridPerKWh: 0.35, rateNightPerKWh: 0.25, priceSource: 'own' as const,
      dataSource: 'evcc',
      rfidTags: [],
    })
    expect(wrapper.emitted('created')).toEqual([[created]])
    expect((wrapper.find('#name').element as HTMLInputElement).value).toBe('')
  })

  it('shows an error message on failure', async () => {
    vi.mocked(api.createGuest).mockRejectedValue(new Error('name and vehicleName are required'))
    const wrapper = mount(AdminGuestForm)

    await wrapper.find('form').trigger('submit.prevent')
    await flushMicrotasks()

    expect(wrapper.text()).toContain('name and vehicleName are required')
  })
  it('sends an optional chosen PIN', async () => {
    vi.mocked(api.createGuest).mockResolvedValue({ id: '1', pin: '2468', link: 'http://x/l/1' })
    const wrapper = mount(AdminGuestForm)

    await wrapper.find('#name').setValue('Bea')
    await wrapper.find('#vehicleName').setValue('vehicle_2')
    await wrapper.find('#pin').setValue('2468')
    await wrapper.find('form').trigger('submit.prevent')
    await new Promise((resolve) => setTimeout(resolve, 0))

    expect(api.createGuest).toHaveBeenCalledWith(expect.objectContaining({ pin: '2468' }))
  })
})

async function flushMicrotasks() {
  await new Promise((resolve) => setTimeout(resolve, 0))
}

describe('AdminGuestForm vehicle suggestions', () => {
  it('offers unassigned EVCC vehicles as suggestions', async () => {
    vi.mocked(api.listVehicles).mockResolvedValue(['vehicle_1', 'vehicle_2'])
    const wrapper = mount(AdminGuestForm)
    await new Promise((resolve) => setTimeout(resolve, 0))

    const options = wrapper.findAll('#vehicleSuggestions option').map((o) => o.attributes('value'))
    expect(options).toEqual(['vehicle_1', 'vehicle_2'])
  })

  it('still works when loading suggestions fails', async () => {
    vi.mocked(api.listVehicles).mockRejectedValue(new Error('boom'))
    const wrapper = mount(AdminGuestForm)
    await new Promise((resolve) => setTimeout(resolve, 0))

    expect(wrapper.findAll('#vehicleSuggestions option')).toHaveLength(0)
  })
})

describe('AdminGuestForm OCPP guest', () => {
  it('sends RFID cards and own prices; hides vehicle and EVCC price', async () => {
    vi.mocked(api.createGuest).mockResolvedValue({ id: '1', pin: '1', link: 'x' })
    vi.mocked(api.getOCPPStatus).mockResolvedValue({
      available: true,
      status: { enabled: true, lastPoll: '', lastError: '', chargerStatus: 'Available', lastIdTag: '0482969A451691', gridPowerKW: null },
      active: [],
      knownTags: ['0482969A451691'],
    })
    const wrapper = mount(AdminGuestForm)
    await flushMicrotasks()
    await wrapper.find('#dataSource').setValue('ocpp')
    expect(wrapper.find('#vehicleName').exists()).toBe(false)
    expect(wrapper.find('#priceSource').exists()).toBe(false)
    expect(wrapper.findAll('#tagSuggestions option').map((o) => o.attributes('value'))).toEqual(['0482969A451691'])

    await wrapper.find('#name').setValue('Anna')
    await wrapper.find('#rfidTags').setValue('0482969A451691, AB12')
    await wrapper.find('form').trigger('submit.prevent')
    await flushMicrotasks()
    expect(api.createGuest).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'Anna', dataSource: 'ocpp', rfidTags: ['0482969A451691', 'AB12'], priceSource: 'own' }),
    )
  })
})
