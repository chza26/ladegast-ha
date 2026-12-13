import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminBackups from './AdminBackups.vue'
import * as api from '../lib/api'
import type { Backups } from '../lib/types'

vi.mock('../lib/api')

const flush = () => new Promise((r) => setTimeout(r, 0))

const now = new Date(2026, 11, 13, 9, 30).toISOString()
const backups = (items: Backups['items']): Backups => ({ enabled: true, dir: '/share/ladegast/backups', items, now })
const today = {
  name: 'ladegast-20261213-030000-auto.db',
  time: new Date(2026, 11, 13, 3, 0).toISOString(),
  reason: 'auto',
  size: 65536,
  stats: { guests: 3, ocppSessions: 12, adjustments: 0 },
}
const older = {
  name: 'ladegast-20261201-120000-update-2026.12.9.db',
  time: new Date(2026, 11, 1, 12, 0).toISOString(),
  reason: 'update-2026.12.9',
  size: 2 * 1024 * 1024,
}

beforeEach(() => {
  vi.resetAllMocks()
  vi.mocked(api.backupDownloadUrl).mockImplementation((n) => `/admin/backups/${n}`)
})

describe('AdminBackups', () => {
  it('shows the status and the list', async () => {
    vi.mocked(api.listBackups).mockResolvedValue(backups([today, older]))
    const w = mount(AdminBackups)
    await flush()
    expect(w.find('[data-testid="backup-status"]').text()).toBe('Letzte Sicherung: heute 03:00 ✓')
    expect(w.find('[data-testid="backup-stale"]').exists()).toBe(false)
    const text = w.find('[data-testid="backup-list"]').text()
    expect(text).toContain('Automatisch · 64 KB · 3 Gäste · 12 Wallbox-Ladungen')
    expect(text).toContain('Vor dem Update auf 2026.12.9 · 2 MB')
    expect(text).toContain('01.12.2026 12:00')
    expect(w.find('a[download]').attributes('href')).toBe(`/admin/backups/${today.name}`)
    expect(w.emitted('stale')?.[0]).toEqual([false])
  })

  it('warns when the last backup is older than 2 days', async () => {
    vi.mocked(api.listBackups).mockResolvedValue(backups([older]))
    const w = mount(AdminBackups)
    await flush()
    expect(w.find('[data-testid="backup-status"]').text()).toContain('⚠')
    expect(w.find('[data-testid="backup-stale"]').text()).toContain('älter als 2 Tage')
    expect(w.emitted('stale')?.[0]).toEqual([true])
  })

  it('backs up now', async () => {
    vi.mocked(api.listBackups).mockResolvedValueOnce(backups([])).mockResolvedValueOnce(backups([today]))
    vi.mocked(api.createBackup).mockResolvedValue(today)
    const w = mount(AdminBackups)
    await flush()
    expect(w.find('[data-testid="backup-status"]').text()).toBe('Noch keine Sicherung')
    await w.find('[data-testid="backup-create"]').trigger('click')
    await flush()
    expect(api.createBackup).toHaveBeenCalled()
    expect(w.text()).toContain('Sicherung angelegt.')
    expect(w.find('[data-testid="backup-status"]').text()).toContain('heute 03:00')
  })

  it('restores after confirmation and reloads', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout'], shouldAdvanceTime: true })
    vi.mocked(api.listBackups).mockResolvedValue(backups([today]))
    vi.mocked(api.restoreBackup).mockResolvedValue({ restored: today.name, safety: 'x' })
    const reload = vi.fn()
    const confirm = vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValueOnce(true)
    const w = mount(AdminBackups, { props: { reload } })
    await flush()
    const button = w.findAll('button').find((b) => b.text() === 'Wiederherstellen')!
    await button.trigger('click')
    expect(api.restoreBackup).not.toHaveBeenCalled()
    await button.trigger('click')
    await flush()
    expect(confirm.mock.calls[1][0]).toContain('vorher gesichert')
    expect(api.restoreBackup).toHaveBeenCalledWith(today.name)
    vi.advanceTimersByTime(1500)
    expect(reload).toHaveBeenCalled()
    vi.useRealTimers()
  })

  it('hides itself without backend support', async () => {
    vi.mocked(api.listBackups).mockRejectedValue(new Error('404'))
    const w = mount(AdminBackups)
    await flush()
    expect(w.find('[data-testid="backups"]').exists()).toBe(false)
  })
})
