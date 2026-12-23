// Mirrors the JSON shapes returned by internal/httpserver (Go backend).

export type Mode = 'smart' | 'now'

/** 'own' = Ladegast's solar/grid rates, 'evcc' = EVCC's session price. */
export type PriceSource = 'own' | 'evcc'

/** Where a guest's sessions come from: EVCC or the OCPP wallbox via Home Assistant. */
export type DataSource = 'evcc' | 'ocpp'

export interface Summary {
  chargedKWh: number
  solarKWh: number
  gridKWh: number
  /** Part of gridKWh billed at the night rate (OCPP only). */
  nightKWh?: number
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
  dataSource?: DataSource
  /** The guest has an RFID card: running wallbox sessions show live. */
  hasCard?: boolean
  /** Poll the live state (wallbox card or EVCC vehicle). */
  live?: boolean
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
  /** Part of gridKWh charged in the night window (OCPP only). */
  nightKWh?: number
  /** Session still in progress (OCPP only). */
  running?: boolean
  costEUR: number
  /** Added by hand by the admin. */
  manual?: boolean
  /** Energy/price changed by hand by the admin. */
  corrected?: boolean
  /** Admin only: identify the session for changes. */
  key?: string
  hidden?: boolean
  adjustmentId?: string
  note?: string
}

export interface AdjustmentInput {
  kind: 'add' | 'edit' | 'hide'
  target?: string
  start?: string
  kWh?: number
  priceEUR?: number
  note?: string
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
  dataSource?: DataSource
  rfidTags?: string[]
  createdAt: string
  linkRegeneratedAt: string
  link: string
  /** Former prices, oldest first: each valid for sessions before `until`. */
  priceHistory?: PricePeriod[]
  paymentReport?: PaymentReport
}

export interface PricePeriod {
  until: string
  rateSolarPerKWh: number
  rateGridPerKWh: number
  rateNightPerKWh: number
  priceSource?: PriceSource
}

export interface CreateGuestInput {
  name: string
  vehicleName: string
  rateSolarPerKWh: number
  rateGridPerKWh: number
  rateNightPerKWh: number
  priceSource: PriceSource
  dataSource?: DataSource
  rfidTags?: string[]
  /** Optional chosen PIN (4-12 digits); the server generates one if omitted. */
  pin?: string
  /** Update only: when changed prices take effect (ISO); default now. */
  pricesValidFrom?: string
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
  /** Cost of the sessions in this settlement's period. */
  amountEUR: number
  /** Balance taken over from before (+ owed, - credit). */
  carryInEUR?: number
  /** amountEUR + carryInEUR */
  dueEUR?: number
  /** Actually transferred. */
  paidEUR?: number
}

/** Charged since the last settlement (or ever) and still unpaid. */
export interface OpenAmount {
  since: string | null
  chargedKWh: number
  solarKWh: number
  gridKWh: number
  /** Due now: periodEUR + carryEUR. Negative = credit. */
  amountEUR: number
  /** Cost of the sessions since the last settlement. */
  periodEUR?: number
  /** Left over from the last payment (+ owed, - credit). */
  carryEUR?: number
}

export interface LifetimeTotals {
  chargedKWh: number
  costEUR: number
  paidEUR: number
}

export interface Settlements {
  settlements: Settlement[]
  open: OpenAmount
  total?: LifetimeTotals
  paymentReport?: PaymentReport
}

// "Ich habe überwiesen": reported by the guest, waiting for the admin
// (rejectedAt set = "nicht erhalten").
export interface PaymentReport {
  reportedAt: string
  amountEUR: number
  rejectedAt?: string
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

/** Live charging state of a guest (OCPP only). */
export interface Live {
  charging: boolean
  /** Plugged in and card recognized, but no power flows yet. */
  waiting?: boolean
  /** Why no power flows: "car" (car takes none), "plan", "cheap", "pv" (EVCC). */
  reason?: string
  /** HH:MM when the night tariff starts, if it has not yet. */
  nightStart?: string
  since?: string
  kWh: number
  powerKW: number
  /** Cost so far; missing when the guest is billed with EVCC's price. */
  costEUR?: number
}

export interface OCPPSettings {
  enabled: boolean
  /** Entity prefix of the charger, e.g. "charger" for sensor.charger_status. */
  device: string
  connectors: number[]
  gridPowerEntity: string
  gridPowerExportPositive: boolean
  nightStart: string
  nightEnd: string
}

export interface OCPPStatus {
  available: boolean
  status: {
    enabled: boolean
    lastPoll: string
    lastError: string
    chargerStatus: string
    lastIdTag: string
    gridPowerKW: number | null
  }
  active: { connector: number; idTag: string; guestName: string; since: string; kWh: number; powerKW: number }[]
  knownTags: string[]
}

export interface OCPPSession {
  id: string
  connector: number
  txId: string
  idTag: string
  guestId: string
  guestName: string
  start: string
  end: string
  kWh: number
  solarKWh: number
  gridNightKWh: number
}

export interface BackupInfo {
  name: string
  time: string
  reason: string
  size: number
  stats?: { guests: number; ocppSessions: number; adjustments: number }
}

export interface Backups {
  enabled: boolean
  dir: string
  items: BackupInfo[]
  now: string
}

// Guest-side actions for "Ich habe überwiesen".
export interface PaymentActions {
  report: () => Promise<unknown>
  withdraw: () => Promise<unknown>
}
