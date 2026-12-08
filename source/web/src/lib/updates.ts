// Update check: the add-on repository's CHANGELOG.md lists each release as
// "## YYYY.MM.N" followed by "- change" lines, newest first. The browser
// reads it straight from GitHub; no data is sent along.
export const CHANGELOG_URL = 'https://raw.githubusercontent.com/chza26/ladegast-ha/main/ladegast/CHANGELOG.md'

export interface Release {
  version: string
  notes: string[]
}

export function parseChangelog(text: string): Release[] {
  const out: Release[] = []
  for (const line of text.split('\n')) {
    const head = line.match(/^##\s+v?(\d{4}\.\d{1,2}\.\d+)/)
    if (head) {
      out.push({ version: head[1], notes: [] })
      continue
    }
    const item = line.match(/^\s*[-*]\s+(.+)/)
    if (item && out.length) out[out.length - 1].notes.push(item[1].trim())
  }
  return out
}

/** Compares YYYY.MM.N versions; NaN when one is not such a version (e.g. "dev"). */
export function compareVersions(a: string, b: string): number {
  const pa = a.split('.').map(Number)
  const pb = b.split('.').map(Number)
  if (pa.length !== 3 || pb.length !== 3 || [...pa, ...pb].some(Number.isNaN)) return NaN
  for (let i = 0; i < 3; i++) if (pa[i] !== pb[i]) return pa[i] - pb[i]
  return 0
}

/** Releases newer than current, newest first; empty if up to date or unknown. */
export async function newerReleases(current: string, fetchText: () => Promise<string> = defaultFetch): Promise<Release[]> {
  if (Number.isNaN(compareVersions(current, current))) return []
  const releases = parseChangelog(await fetchText())
  return releases.filter((r) => compareVersions(r.version, current) > 0)
}

async function defaultFetch(): Promise<string> {
  const res = await fetch(CHANGELOG_URL, { cache: 'no-store', credentials: 'omit' })
  if (!res.ok) throw new Error(`changelog: ${res.status}`)
  return res.text()
}
