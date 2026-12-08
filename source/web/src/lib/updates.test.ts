import { describe, expect, it } from 'vitest'
import { compareVersions, newerReleases, parseChangelog } from './updates'

const log = `# Changelog

## 2026.12.8
- Neu A
- Neu B

## 2026.12.7
- Alt

## 2026.11.3
- Älter
`

describe('updates', () => {
  it('parses releases with notes', () => {
    expect(parseChangelog(log)).toEqual([
      { version: '2026.12.8', notes: ['Neu A', 'Neu B'] },
      { version: '2026.12.7', notes: ['Alt'] },
      { version: '2026.11.3', notes: ['Älter'] },
    ])
  })

  it('compares year.month.number numerically', () => {
    expect(compareVersions('2026.12.10', '2026.12.9')).toBeGreaterThan(0)
    expect(compareVersions('2027.1.1', '2026.12.9')).toBeGreaterThan(0)
    expect(compareVersions('dev', '2026.12.9')).toBeNaN()
  })

  it('returns only newer releases and nothing for dev builds', async () => {
    expect((await newerReleases('2026.12.7', async () => log)).map((r) => r.version)).toEqual(['2026.12.8'])
    expect(await newerReleases('2026.12.8', async () => log)).toEqual([])
    expect(await newerReleases('dev', async () => log)).toEqual([])
  })
})
