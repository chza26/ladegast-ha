<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { createGuest, getOCPPStatus, listVehicles } from '../lib/api'
import { parseTags } from '../lib/tags'
import type { CreatedGuest, DataSource, PriceSource } from '../lib/types'

const emit = defineEmits<{ created: [guest: CreatedGuest]; cancel: [] }>()

const name = ref('')
const vehicleName = ref('')
const rateSolarPerKWh = ref(0.1)
const rateGridPerKWh = ref(0.35)
const rateNightPerKWh = ref(0.25)
const priceSource = ref<PriceSource>('own')
const dataSource = ref<DataSource>('evcc')
const rfidTags = ref('')
const knownTags = ref<string[]>([])
const pin = ref('')
const error = ref('')
const submitting = ref(false)
const vehicles = ref<string[]>([])

async function loadVehicles() {
  try {
    vehicles.value = (await listVehicles()) ?? []
  } catch {
    vehicles.value = [] // suggestions are optional; free text still works
  }
}
async function loadTags() {
  try {
    knownTags.value = (await getOCPPStatus())?.knownTags ?? []
  } catch {
    knownTags.value = [] // only suggestions
  }
}
onMounted(() => {
  void loadVehicles()
  void loadTags()
})

async function onSubmit() {
  error.value = ''
  submitting.value = true
  try {
    const created = await createGuest({
      name: name.value,
      vehicleName: vehicleName.value,
      rateSolarPerKWh: rateSolarPerKWh.value,
      rateGridPerKWh: rateGridPerKWh.value,
      rateNightPerKWh: rateNightPerKWh.value,
      priceSource: dataSource.value === 'ocpp' ? 'own' : priceSource.value,
      dataSource: dataSource.value,
      rfidTags: dataSource.value === 'ocpp' ? parseTags(rfidTags.value) : [],
      pin: pin.value || undefined,
    })
    emit('created', created)
    void loadVehicles()
    name.value = ''
    vehicleName.value = ''
    rfidTags.value = ''
    pin.value = ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Anlegen fehlgeschlagen'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <form class="space-y-4" @submit.prevent="onSubmit">
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <div>
        <label for="name" class="field-label">Name</label>
        <input
          id="name"
          v-model="name"
          required
          class="field"
        />
      </div>
      <div>
        <label for="dataSource" class="field-label">Datenquelle</label>
        <select id="dataSource" v-model="dataSource" class="field">
          <option value="evcc">EVCC (Fahrzeug)</option>
          <option value="ocpp">Wallbox über OCPP (RFID-Karte)</option>
        </select>
      </div>
      <div v-if="dataSource === 'ocpp'" class="sm:col-span-2">
        <label for="rfidTags" class="field-label">RFID-Karte(n)</label>
        <input
          id="rfidTags"
          v-model="rfidTags"
          list="tagSuggestions"
          autocomplete="off"
          placeholder="z. B. 0482969A451691 – mehrere mit Komma trennen"
          class="field font-mono"
        />
        <datalist id="tagSuggestions">
          <option v-for="t in knownTags" :key="t" :value="t" />
        </datalist>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Vorschläge: zuletzt an der Wallbox benutzte Karten.</p>
      </div>
      <div v-if="dataSource === 'evcc'">
        <label for="vehicleName" class="field-label">EVCC-Fahrzeugname</label>
        <input
          id="vehicleName"
          v-model="vehicleName"
          list="vehicleSuggestions"
          required
          autocomplete="off"
          class="field"
        />
        <datalist id="vehicleSuggestions">
          <option v-for="v in vehicles" :key="v" :value="v" />
        </datalist>
      </div>
      <div v-if="dataSource === 'evcc'" class="sm:col-span-2">
        <label for="priceSource" class="field-label">Abrechnung</label>
        <select id="priceSource" v-model="priceSource" class="field">
          <option value="own">Eigene Preise (Sonne / Netz)</option>
          <option value="evcc">Preis von EVCC übernehmen (live)</option>
        </select>
      </div>
      <div>
        <label for="rateSolar" class="field-label">Preis Sonne (EUR/kWh)</label>
        <input
          id="rateSolar"
          v-model.number="rateSolarPerKWh"
          type="number"
          step="0.01"
          min="0"
          required
          class="field"
        />
      </div>
      <div>
        <label for="rateGrid" class="field-label">Preis Netz (EUR/kWh)</label>
        <input
          id="rateGrid"
          v-model.number="rateGridPerKWh"
          type="number"
          step="0.01"
          min="0"
          required
          class="field"
        />
      </div>
      <div>
        <label for="rateNight" class="field-label">Preis Nachtstrom (EUR/kWh)</label>
        <input
          id="rateNight"
          v-model.number="rateNightPerKWh"
          type="number"
          step="0.01"
          min="0"
          required
          class="field"
        />
      </div>
      <div>
        <label for="pin" class="field-label">PIN (optional)</label>
        <input
          id="pin"
          v-model="pin"
          inputmode="numeric"
          pattern="[0-9]{4,12}"
          maxlength="12"
          autocomplete="off"
          placeholder="Leer lassen für eine zufällige 6-stellige PIN"
          title="4 bis 12 Ziffern"
          class="field"
        />
      </div>
    </div>
    <div class="flex flex-wrap gap-2">
      <button type="submit" :disabled="submitting" class="btn-primary">Gast anlegen</button>
      <button type="button" class="btn-outline" @click="emit('cancel')">Abbrechen</button>
    </div>
    <p v-if="error" role="alert" class="alert-error">
      {{ error }}
    </p>
  </form>
</template>
