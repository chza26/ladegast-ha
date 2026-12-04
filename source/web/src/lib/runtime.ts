// Runtime settings the Go server injects into index.html. Inside Home
// Assistant's ingress panel the app lives below a path prefix such as
// /api/hassio_ingress/<token>/ and the admin is signed in through HA.

interface RuntimeConfig {
  base: string
  ingress: boolean
  /** Release number (YYYY.MM.N); empty when unknown. */
  version: string
}

declare global {
  interface Window {
    __LADEGAST__?: Partial<RuntimeConfig>
  }
}

export function runtime(): RuntimeConfig {
  const c = window.__LADEGAST__
  return { base: c?.base || '/', ingress: c?.ingress === true, version: c?.version || '' }
}

/** Prefixes an absolute API path with the base path (no-op outside ingress). */
export function apiUrl(path: string): string {
  if (!path.startsWith('/')) return path
  return runtime().base.replace(/\/$/, '') + path
}
