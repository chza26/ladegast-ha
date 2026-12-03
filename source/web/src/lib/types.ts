// Mirrors the JSON shapes returned by internal/httpserver (Go backend).

export type Mode = 'smart' | 'now'

/** 'own' = Ladegast's solar/grid rates, 'evcc' = EVCC's session price. */
export type PriceSource = 'own' | 'evcc'

export interface Summary {
  chargedKWh: number
  solarKWh: number
  gridKWh: number
  costEUR: number
}

export interface GuestInfo {
  id: string
  name: string
  rateSolarPerKWh: number
  rateGridPerKWh: number
  /** Night-time rate, shown for information only. */
  rateNightPerKWh: number
  priceSource: PriceSource
}

export interface Dashboard {
  guest: GuestInfo
  today: Summary
  thisWeek: Summary
  thisMonth: Summary
  thisYear: Summary
}

export interface SessionView {
  created: string
  finished: string
  chargedKWh: number
  solarKWh: number
  gridKWh: number
  costEUR: number
}

export interface GuestStatus {
  authenticated: boolean
}

export interface Guest {
  id: string
  name: string
  vehicleName: string
  rateSolarPerKWh: number
  rateGridPerKWh: number
  rateNightPerKWh: number
  priceSource: PriceSource
  createdAt: string
  linkRegeneratedAt: string
  link: string
}

export interface CreateGuestInput {
  name: string
  vehicleName: string
  rateSolarPerKWh: number
  rateGridPerKWh: number
  rateNightPerKWh: number
  priceSource: PriceSource
  /** Optional chosen PIN (4-12 digits); the server generates one if omitted. */
  pin?: string
}

export interface CreatedGuest {
  id: string
  pin: string
  link: string
}

export interface RegeneratedLink {
  id: string
  link: string
}

export interface Settlement {
  id: string
  at: string
  chargedKWh: number
  solarKWh: number
  gridKWh: number
  amountEUR: number
}

/** Charged since the last settlement (or ever) and still unpaid. */
export interface OpenAmount {
  since: string | null
  chargedKWh: number
  solarKWh: number
  gridKWh: number
  amountEUR: number
}

export interface Settlements {
  settlements: Settlement[]
  open: OpenAmount
}

export interface InfluxSettings {
  url: string
  org: string
  bucket: string
  measurement: string
  field: string
  /** The token is write-only; the server only says whether one is stored. */
  tokenSet: boolean
}

export interface Settings {
  /** Battery SoC (%) below which PV energy is billed as grid; 0 = off. */
  batteryMinSoc: number
  influx: InfluxSettings
}

export interface SettingsInput {
  batteryMinSoc: number
  influx: Omit<InfluxSettings, 'tokenSet'> & { token?: string }
}
