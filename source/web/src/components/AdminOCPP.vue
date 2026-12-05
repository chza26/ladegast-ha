<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { getOCPPSettings, getOCPPStatus, updateOCPPSettings } from '../lib/api'
import type { OCPPStatus } from '../lib/types'
import { formatKWhValue } from '../lib/format'

// Wallbox via Home Assistant's OCPP integration: settings and live status.
const loaded = ref(false)
const enabled = ref(false)
const device = ref('charger')
const connector1 = ref(true)
const connector2 = ref(false)
const gridPowerEntity = ref('')
const exportPositive = ref(false)
const nightStart = ref('22:00')
const nightEnd = ref('06:00')

const status = ref<OCPPStatus | null>(null)
const error = ref('')
const saved = ref(false)
const saving = ref(false)
let timer: ReturnType<typeof setInterval> | undefined

async function loadStatus() {
  try {
    status.value = await getOCPPStatus()
  } catch {
    // keep the last status
  }
}

async function load() {
  try {
    const s = await getOCPPSettings()
    enabled.value = s.enabled
    device.value = s.device
    connector1.value = s.connectors.includes(1)
    connector2.value = s.connectors.includes(2)
    gridPowerEntity.value = s.gridPowerEntity
    exportPositive.value = s.gridPowerExportPositive
    nightStart.value = s.nightStart || '22:00'
    nightEnd.value = s.nightEnd || '06:00'
    loaded.value = true
  } catch {
    loaded.value = false // e.g. older backend: hide the section
  }
  await loadStatus()
}

async function onSubmit() {
  error.value = ''
  saved.value = false
  saving.value = true
  try {
    const connectors = [connector1.value && 1, connector2.value && 2].filter((c): c is number => typeof c === 'number')
    await updateOCPPSettings({
      enabled: enabled.value,
      device: device.value.trim(),
      connectors: connectors.length ? connectors : [1],
      gridPowerEntity: gridPowerEntity.value.trim(),
      gridPowerExportPositive: exportPositive.value,
      nightStart: nightStart.value,
      nightEnd: nightEnd.value,
    })
    saved.value = true
    await loadStatus()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Speichern fehlgeschlagen'
  } finally {
    saving.value = false
  }
}

const headerStatus = computed(() => {
  if (!enabled.value) return 'aus'
  const s = status.value?.status
  if (s?.lastError) return 'Fehler'
  if (status.value?.active.length) return 'lädt'
  return s?.chargerStatus ? `aktiv · ${s.chargerStatus}` : 'aktiv'
})

const time = new Intl.DateTimeFormat('de-DE', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
const fmtTime = (iso?: string) => (iso && !iso.startsWith('0001') ? time.format(new Date(iso)) : '–')
const kw = (v: number) => new Intl.NumberFormat('de-DE', { maximumFractionDigits: 2 }).format(v)

onMounted(() => {
  void load()
  timer = setInterval(loadStatus, 15_000)
})
onUnmounted(() => clearInterval(timer))
</script>

<template>
  <details v-if="loaded" class="box group mt-6" data-testid="ocpp-settings">
    <summary class="flex cursor-pointer list-none items-center justify-between gap-4 [&::-webkit-details-marker]:hidden">
      <h2 class="heading">Wallbox (OCPP)</h2>
      <span class="flex items-center gap-3 text-sm text-gray-500 dark:text-gray-400">
        <span data-testid="ocpp-header-status" :class="headerStatus === 'Fehler' ? 'font-bold text-red-600 dark:text-red-400' : ''">{{ headerStatus }}</span>
        <span aria-hidden="true" class="transition-transform group-open:rotate-180">▾</span>
      </span>
    </summary>

    <p class="mt-4 mb-4 text-sm text-gray-500 dark:text-gray-400">
      Ladegast liest die Sensoren der OCPP-Integration in Home Assistant und speichert jeden Ladevorgang selbst. Gäste mit
      der Datenquelle „Wallbox“ werden über ihre RFID-Karte zugeordnet.
    </p>

    <p v-if="status && !status.available" class="alert-error mb-4">
      Keine Verbindung zu Home Assistant möglich – OCPP funktioniert nur, wenn Ladegast als Home-Assistant-Add-on läuft.
    </p>

    <div v-if="status && enabled" class="mb-4 rounded-[10px] border border-gray-200 p-3 text-sm dark:border-gray-800" data-testid="ocpp-status">
      <dl class="grid grid-cols-2 gap-x-4 gap-y-1 sm:grid-cols-4">
        <div><dt class="text-xs text-gray-500">Wallbox</dt><dd class="font-semibold">{{ status.status.chargerStatus || '–' }}</dd></div>
        <div><dt class="text-xs text-gray-500">Letzte Karte</dt><dd class="font-mono font-semibold">{{ status.status.lastIdTag || '–' }}</dd></div>
        <div>
          <dt class="text-xs text-gray-500">Netzbezug</dt>
          <dd class="font-semibold">{{ status.status.gridPowerKW == null ? '–' : `${kw(status.status.gridPowerKW)} kW` }}</dd>
        </div>
        <div><dt class="text-xs text-gray-500">Letzter Abruf</dt><dd class="font-semibold">{{ fmtTime(status.status.lastPoll) }}</dd></div>
      </dl>
      <p v-if="status.status.lastError" role="alert" class="mt-2 text-red-600 dark:text-red-400">{{ status.status.lastError }}</p>
      <ul v-if="status.active.length" class="mt-2 space-y-1">
        <li v-for="a in status.active" :key="a.connector" class="text-emerald-700 dark:text-emerald-400">
          ● Anschluss {{ a.connector }} lädt: {{ formatKWhValue(a.kWh) }} kWh, {{ kw(a.powerKW) }} kW –
          {{ a.guestName || `unbekannte Karte ${a.idTag || ''}` }}
        </li>
      </ul>
    </div>

    <form class="space-y-4" @submit.prevent="onSubmit">
      <label class="flex items-center gap-2 text-sm font-semibold">
        <input id="ocppEnabled" v-model="enabled" type="checkbox" class="size-4" />
        Ladevorgänge über OCPP erfassen
      </label>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="ocppDevice" class="field-label">Gerätename in Home Assistant</label>
          <input id="ocppDevice" v-model="device" placeholder="charger" class="field font-mono" />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Der Teil zwischen „sensor.“ und „_status“, z. B. sensor.<b>charger</b>_status</p>
        </div>
        <div>
          <span class="field-label">Anschlüsse</span>
          <div class="flex gap-4 pt-2 text-sm">
            <label class="flex items-center gap-2"><input id="ocppConn1" v-model="connector1" type="checkbox" class="size-4" />Anschluss 1</label>
            <label class="flex items-center gap-2"><input id="ocppConn2" v-model="connector2" type="checkbox" class="size-4" />Anschluss 2</label>
          </div>
        </div>
        <div>
          <label for="ocppGrid" class="field-label">Netzbezug-Sensor (für Sonne/Netz)</label>
          <input id="ocppGrid" v-model="gridPowerEntity" placeholder="sensor.netzbezug_leistung" class="field font-mono" />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Leistung in W oder kW. Leer = alles zählt als Netzstrom.</p>
        </div>
        <div>
          <span class="field-label">Vorzeichen des Sensors</span>
          <label class="flex items-center gap-2 pt-2 text-sm">
            <input id="ocppExportPositive" v-model="exportPositive" type="checkbox" class="size-4" />
            Einspeisung ist positiv (Netzbezug negativ)
          </label>
        </div>
        <div>
          <label for="ocppNightStart" class="field-label">Nachtstrom ab</label>
          <input id="ocppNightStart" v-model="nightStart" type="time" class="field" />
        </div>
        <div>
          <label for="ocppNightEnd" class="field-label">Nachtstrom bis</label>
          <input id="ocppNightEnd" v-model="nightEnd" type="time" class="field" />
        </div>
      </div>
      <p v-if="error" role="alert" class="alert-error">{{ error }}</p>
      <p v-if="saved" class="alert-success">Gespeichert.</p>
      <button type="submit" class="btn-primary" :disabled="saving">Speichern</button>
    </form>
  </details>
</template>
