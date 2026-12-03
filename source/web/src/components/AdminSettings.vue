<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getSettings, updateSettings } from '../lib/api'

const loaded = ref(false)
const batteryMinSoc = ref(0)
const url = ref('')
const org = ref('')
const bucket = ref('')
const measurement = ref('')
const field = ref('')
const token = ref('')
const tokenSet = ref(false)
const error = ref('')
const saved = ref(false)
const saving = ref(false)

onMounted(async () => {
  try {
    const s = await getSettings()
    batteryMinSoc.value = s.batteryMinSoc
    url.value = s.influx.url
    org.value = s.influx.org
    bucket.value = s.influx.bucket
    measurement.value = s.influx.measurement
    field.value = s.influx.field
    tokenSet.value = s.influx.tokenSet
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Einstellungen konnten nicht geladen werden'
  } finally {
    loaded.value = true
  }
})

async function onSubmit() {
  error.value = ''
  saved.value = false
  saving.value = true
  try {
    const s = await updateSettings({
      batteryMinSoc: batteryMinSoc.value,
      influx: {
        url: url.value.trim(),
        org: org.value.trim(),
        bucket: bucket.value.trim(),
        measurement: measurement.value.trim(),
        field: field.value.trim(),
        token: token.value || undefined,
      },
    })
    tokenSet.value = s.influx.tokenSet
    token.value = ''
    saved.value = true
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Speichern fehlgeschlagen'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <details v-if="loaded" class="box group mt-6" data-testid="battery-settings">
    <summary class="flex cursor-pointer list-none items-center justify-between gap-4 [&::-webkit-details-marker]:hidden">
      <h2 class="heading">Batterie-Mindeststand (optional)</h2>
      <span class="flex items-center gap-3 text-sm text-gray-500 dark:text-gray-400">
        <span data-testid="battery-status">{{ batteryMinSoc > 0 ? `aktiv: ${batteryMinSoc} %` : 'aus' }}</span>
        <span aria-hidden="true" class="transition-transform group-open:rotate-180">▾</span>
      </span>
    </summary>
    <p class="mt-4 mb-4 text-sm text-gray-500 dark:text-gray-400">
      EVCC rechnet PV-Energie auch dann als Sonnenstrom ab, wenn sie sonst die Hausbatterie geladen hätte. Liegt der
      Batterie-Ladestand unter diesem Wert, wird die Energie als Netzstrom abgerechnet. Der Verlauf wird aus einer
      InfluxDB (v2) gelesen. Ohne Eintrag gelten die EVCC-Werte unverändert.
    </p>
    <form class="space-y-4" @submit.prevent="onSubmit">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="batteryMinSoc" class="field-label">Mindeststand Batterie (%, 0 = aus)</label>
          <input id="batteryMinSoc" v-model.number="batteryMinSoc" type="number" min="0" max="100" step="1" required class="field" />
        </div>
        <div>
          <label for="influxUrl" class="field-label">InfluxDB-URL</label>
          <input id="influxUrl" v-model="url" type="url" placeholder="http://influxdb:8086" class="field" />
        </div>
        <div>
          <label for="influxOrg" class="field-label">Organisation</label>
          <input id="influxOrg" v-model="org" class="field" />
        </div>
        <div>
          <label for="influxBucket" class="field-label">Bucket</label>
          <input id="influxBucket" v-model="bucket" class="field" />
        </div>
        <div>
          <label for="influxToken" class="field-label">API-Token</label>
          <input
            id="influxToken"
            v-model="token"
            type="password"
            autocomplete="off"
            :placeholder="tokenSet ? 'gespeichert (leer lassen = behalten)' : ''"
            class="field"
          />
        </div>
        <div>
          <label for="influxMeasurement" class="field-label">Measurement (Standard: batterySoc)</label>
          <input id="influxMeasurement" v-model="measurement" placeholder="batterySoc" class="field" />
        </div>
        <div>
          <label for="influxField" class="field-label">Feld (Standard: value)</label>
          <input id="influxField" v-model="field" placeholder="value" class="field" />
        </div>
      </div>
      <p v-if="error" role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">{{ error }}</p>
      <p v-if="saved" class="alert-success">Gespeichert.</p>
      <button type="submit" class="btn-primary" :disabled="saving">Speichern</button>
    </form>
  </details>
</template>
