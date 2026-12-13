<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { createAdjustment, deleteAdjustment, listGuestSessionsAdmin, viewAsSettlements } from '../lib/api'
import { clearSessionCache } from '../lib/sessionCache'
import { formatDateTime, formatEUR, formatKWhValue } from '../lib/format'
import type { Guest, SessionView } from '../lib/types'

// Add sessions by hand and correct or hide recorded ones: only those after
// the last settlement, so paid amounts never change. Manual entries carry
// energy and a fixed price, without a solar/grid split.
const props = defineProps<{ guest: Guest }>()
const emit = defineEmits<{ changed: [] }>()

const sessions = ref<SessionView[]>([])
const since = ref<Date | null>(null)
const loaded = ref(false)
const error = ref('')
const busy = ref(false)

type Draft = { mode: 'add' | 'edit'; key?: string; start: string; kWh: string; price: string; note: string; priceTouched: boolean }
const draft = ref<Draft | null>(null)

function localInput(d: Date): string {
  const x = new Date(d)
  x.setMinutes(x.getMinutes() - x.getTimezoneOffset())
  return x.toISOString().slice(0, 16)
}
const maxStart = localInput(new Date())
const minStart = computed(() => (since.value ? localInput(new Date(since.value.getTime() + 60_000)) : undefined))

// Sessions that can still be changed: after the last settlement, not running.
const editable = computed(() =>
  sessions.value.filter((s) => !s.running && (!since.value || new Date(s.created).getTime() > since.value.getTime())),
)
const lockedCount = computed(() => sessions.value.length - editable.value.length - sessions.value.filter((s) => s.running).length)

async function load() {
  error.value = ''
  try {
    const [list, settlements] = await Promise.all([listGuestSessionsAdmin(props.guest.id), viewAsSettlements(props.guest.id)])
    sessions.value = list ?? []
    since.value = settlements.open.since ? new Date(settlements.open.since) : null
    loaded.value = true
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Laden fehlgeschlagen'
  }
}

const num = (v: string) => Number(String(v).replace(',', '.'))
const suggested = (kWh: string) => (Number.isFinite(num(kWh)) ? (num(kWh) * props.guest.rateGridPerKWh).toFixed(2) : '')

// Until the price is typed by hand it follows kWh × grid rate.
watch(
  () => draft.value?.kWh,
  (kWh) => {
    if (draft.value && !draft.value.priceTouched && kWh !== undefined) draft.value.price = suggested(kWh)
  },
)

function startAdd() {
  draft.value = { mode: 'add', start: maxStart, kWh: '', price: '', note: '', priceTouched: false }
}
function startEdit(s: SessionView) {
  draft.value = {
    mode: 'edit',
    key: s.key,
    start: localInput(new Date(s.created)),
    kWh: s.chargedKWh.toFixed(2),
    price: s.costEUR.toFixed(2),
    note: s.note ?? '',
    priceTouched: true,
  }
}

async function run(action: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action()
    draft.value = null
    clearSessionCache(`admin:${props.guest.id}`)
    await load()
    emit('changed')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Speichern fehlgeschlagen'
  } finally {
    busy.value = false
  }
}

function save() {
  const d = draft.value
  if (!d) return
  const kWh = num(d.kWh)
  const priceEUR = num(d.price)
  if (!(kWh > 0) || !(priceEUR >= 0)) {
    error.value = 'Bitte gültige kWh (über 0) und einen Betrag angeben.'
    return
  }
  const base = { kWh, priceEUR, note: d.note.trim() }
  run(() =>
    d.mode === 'add'
      ? createAdjustment(props.guest.id, { kind: 'add', start: new Date(d.start).toISOString(), ...base })
      : createAdjustment(props.guest.id, { kind: 'edit', target: d.key, ...base }),
  )
}

function hide(s: SessionView) {
  if (!window.confirm(`Ladung vom ${formatDateTime(s.created)} ausblenden? Sie wird dann nicht berechnet.`)) return
  run(() => createAdjustment(props.guest.id, { kind: 'hide', target: s.key }))
}

function revert(s: SessionView) {
  const what = s.manual ? 'Nachgetragene Ladung löschen?' : 'Änderung zurücksetzen? Es gelten wieder die aufgezeichneten Werte.'
  if (!s.adjustmentId || !window.confirm(what)) return
  run(() => deleteAdjustment(props.guest.id, s.adjustmentId!))
}

onMounted(load)
</script>

<template>
  <div class="space-y-3 rounded-[10px] bg-gray-100 p-3 text-sm dark:bg-gray-950" data-testid="session-editor">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-gray-500 dark:text-gray-400">
        Seit der letzten Abrechnung<template v-if="since"> ({{ formatDateTime(since.toISOString()) }})</template>
      </p>
      <button v-if="!draft" type="button" class="btn-outline" :disabled="!loaded" @click="startAdd">+ Ladung nachtragen</button>
    </div>

    <form v-if="draft" class="grid grid-cols-2 gap-2 rounded-[10px] bg-white p-3 sm:grid-cols-4 dark:bg-gray-900" data-testid="session-draft" @submit.prevent="save">
      <p class="col-span-2 font-semibold sm:col-span-4">{{ draft.mode === 'add' ? 'Ladung nachtragen' : 'Ladung korrigieren' }}</p>
      <div class="col-span-2">
        <label class="field-label" for="draft-start">Beginn</label>
        <input
          id="draft-start"
          v-model="draft.start"
          type="datetime-local"
          required
          :disabled="draft.mode === 'edit'"
          :min="minStart"
          :max="maxStart"
          class="field"
        />
      </div>
      <div>
        <label class="field-label" for="draft-kwh">Geladen (kWh)</label>
        <input id="draft-kwh" v-model="draft.kWh" inputmode="decimal" required class="field text-right tabular-nums" />
      </div>
      <div>
        <label class="field-label" for="draft-price">Betrag (€)</label>
        <input id="draft-price" v-model="draft.price" inputmode="decimal" required class="field text-right tabular-nums" @input="draft.priceTouched = true" />
      </div>
      <div class="col-span-2 sm:col-span-4">
        <label class="field-label" for="draft-note">Notiz (nur für dich)</label>
        <input id="draft-note" v-model="draft.note" maxlength="200" placeholder="z. B. Wallbox offline" class="field" />
      </div>
      <p v-if="!draft.priceTouched" class="col-span-2 text-xs text-gray-500 sm:col-span-4 dark:text-gray-400">
        Vorschlag: kWh × Netzpreis ({{ formatEUR(guest.rateGridPerKWh) }}/kWh). Du kannst den Betrag frei ändern.
      </p>
      <div class="col-span-2 flex gap-2 sm:col-span-4">
        <button type="submit" class="btn-primary" :disabled="busy">Speichern</button>
        <button type="button" class="btn-outline" @click="draft = null">Abbrechen</button>
      </div>
    </form>

    <ul v-if="editable.length" class="divide-y divide-gray-200 dark:divide-gray-800">
      <li v-for="s in editable" :key="s.key" class="flex flex-wrap items-center justify-between gap-2 py-2" :class="s.hidden ? 'opacity-60' : ''" data-testid="editable-session">
        <span>
          <span :class="s.hidden ? 'line-through' : 'font-semibold'">{{ formatDateTime(s.created) }}</span>
          <span class="ml-2 tabular-nums">{{ formatKWhValue(s.chargedKWh) }} kWh · {{ formatEUR(s.costEUR) }}</span>
          <span v-if="s.manual" class="ml-1.5 rounded bg-gray-200 px-1 text-[10px] font-bold uppercase dark:bg-gray-800">nachgetragen</span>
          <span v-else-if="s.corrected" class="ml-1.5 rounded bg-gray-200 px-1 text-[10px] font-bold uppercase dark:bg-gray-800">korrigiert</span>
          <span v-else-if="s.hidden" class="ml-1.5 rounded bg-gray-200 px-1 text-[10px] font-bold uppercase dark:bg-gray-800">ausgeblendet</span>
          <span v-if="s.note" class="block text-xs text-gray-500 dark:text-gray-400">{{ s.note }}</span>
        </span>
        <span class="flex gap-1.5">
          <button v-if="!s.hidden && !s.manual" type="button" class="btn-outline !px-2.5" :aria-label="`Ladung vom ${formatDateTime(s.created)} korrigieren`" :disabled="busy" @click="startEdit(s)">✎</button>
          <button v-if="!s.hidden && !s.manual && !s.corrected" type="button" class="btn-outline" :disabled="busy" @click="hide(s)">Ausblenden</button>
          <button v-if="s.manual || s.corrected || s.hidden" type="button" class="btn-outline" :disabled="busy" @click="revert(s)">
            {{ s.manual ? 'Löschen' : 'Zurücksetzen' }}
          </button>
        </span>
      </li>
    </ul>
    <p v-else-if="loaded" class="text-gray-400">Keine Ladungen seit der letzten Abrechnung.</p>
    <p v-if="lockedCount > 0" class="text-xs text-gray-500 dark:text-gray-400">
      Ältere Ladungen sind bereits abgerechnet und können nicht mehr geändert werden.
    </p>
    <p v-if="error" role="alert" class="alert-error">{{ error }}</p>
  </div>
</template>
