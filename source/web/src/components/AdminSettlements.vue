<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { createSettlement, deleteSettlement, viewAsSettlements } from '../lib/api'
import { formatDateTime, formatEUR, formatKWhValue } from '../lib/format'
import type { Settlements } from '../lib/types'
import PayForm from './PayForm.vue'

const props = defineProps<{ guestId: string; guestName: string }>()

const data = ref<Settlements | null>(null)
const error = ref('')
const busy = ref(false)

// datetime-local value ("YYYY-MM-DDTHH:mm") in local time
function localNow(): string {
  const d = new Date()
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset())
  return d.toISOString().slice(0, 16)
}
const maxAt = localNow()
const at = ref(maxAt)

const payOpen = ref(false)
const customPaid = ref('')

const rows = computed(() => [...(data.value?.settlements ?? [])].reverse())

async function load() {
  error.value = ''
  try {
    data.value = await viewAsSettlements(props.guestId)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Laden fehlgeschlagen'
  }
}

async function run(action: () => Promise<unknown>, failure: string) {
  busy.value = true
  error.value = ''
  try {
    await action()
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : failure
  } finally {
    busy.value = false
  }
}

function payNow(paidEUR: number) {
  run(() => createSettlement(props.guestId, new Date().toISOString(), paidEUR), 'Abrechnung fehlgeschlagen').then(() => {
    if (!error.value) payOpen.value = false
  })
}

function create() {
  if (!at.value) return
  const when = new Date(at.value)
  const raw = customPaid.value.trim().replace(',', '.')
  const paid = raw === '' ? undefined : Number(raw)
  if (paid !== undefined && !(paid >= 0)) {
    error.value = 'Bitte einen gültigen Betrag eingeben.'
    return
  }
  const what = paid === undefined ? 'Alles bis dahin gilt als bezahlt.' : `Bezahlt: ${formatEUR(paid)}.`
  if (!window.confirm(`Abrechnung für ${props.guestName} zum ${formatDateTime(when.toISOString())} anlegen? ${what}`)) return
  run(() => createSettlement(props.guestId, when.toISOString(), paid), 'Abrechnung fehlgeschlagen')
}

function remove(id: string, at: string) {
  if (!window.confirm(`Abrechnung vom ${formatDateTime(at)} löschen?`)) return
  run(() => deleteSettlement(props.guestId, id), 'Löschen fehlgeschlagen')
}

onMounted(load)
</script>

<template>
  <div class="space-y-3 rounded-[10px] bg-gray-100 p-3 dark:bg-gray-950">
    <dl v-if="data?.total" class="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4" data-testid="guest-total">
      <div><dt class="text-xs text-gray-500 dark:text-gray-400">Geladen gesamt</dt><dd class="font-semibold tabular-nums">{{ formatKWhValue(data.total.chargedKWh) }} kWh</dd></div>
      <div><dt class="text-xs text-gray-500 dark:text-gray-400">Kosten gesamt</dt><dd class="font-semibold tabular-nums">{{ formatEUR(data.total.costEUR) }}</dd></div>
      <div><dt class="text-xs text-gray-500 dark:text-gray-400">Bezahlt gesamt</dt><dd class="font-semibold tabular-nums">{{ formatEUR(data.total.paidEUR) }}</dd></div>
      <div>
        <dt class="text-xs text-gray-500 dark:text-gray-400">{{ data.open.amountEUR <= -0.005 ? 'Guthaben' : 'Offen' }}</dt>
        <dd class="font-bold tabular-nums" :class="data.open.amountEUR <= -0.005 ? 'text-emerald-700 dark:text-emerald-400' : ''">{{ formatEUR(Math.abs(data.open.amountEUR)) }}</dd>
      </div>
    </dl>
    <div class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-200 pt-3 dark:border-gray-800">
      <p class="text-sm">
        <span class="text-gray-400">Offen<template v-if="data?.open.since"> seit {{ formatDateTime(data.open.since) }}</template>:</span>
        <span class="ml-1 font-semibold">{{ data ? formatEUR(data.open.amountEUR) : '...' }}</span>
        <span v-if="data && Math.abs(data.open.carryEUR ?? 0) >= 0.005" class="block text-xs text-gray-500 dark:text-gray-400" data-testid="carry">
          {{ (data.open.carryEUR ?? 0) > 0 ? `inkl. ${formatEUR(data.open.carryEUR ?? 0)} Rest aus der letzten Zahlung` : `abzgl. ${formatEUR(-(data.open.carryEUR ?? 0))} Guthaben` }}
        </span>
      </p>
      <button
        v-if="!payOpen"
        type="button"
        :disabled="busy || !data || data.open.amountEUR < 0.005"
        class="btn-primary"
        @click="payOpen = true"
      >
        ✓ Bezahlt
      </button>
    </div>
    <PayForm v-if="payOpen && data" :dueEUR="data.open.amountEUR" :busy="busy" @confirm="payNow" @cancel="payOpen = false" />
    <details class="group text-sm" data-testid="settlement-history">
      <summary class="cursor-pointer list-none text-gray-500 select-none [&::-webkit-details-marker]:hidden dark:text-gray-400">
        <span class="inline-block transition-transform group-open:rotate-90">▸</span>
        Verlauf ({{ rows.length }}) · anderes Datum
      </summary>
      <div class="mt-2 space-y-2">
        <form class="flex flex-wrap items-center gap-2" @submit.prevent="create">
          <input v-model="at" type="datetime-local" aria-label="Abrechnungsdatum" required :max="maxAt" class="field !w-auto" />
          <input v-model="customPaid" inputmode="decimal" aria-label="Bezahlter Betrag" placeholder="Betrag (leer = genau)" class="field !w-40" />
          <button type="submit" :disabled="busy || !data" class="btn-outline">Bis zu diesem Zeitpunkt abrechnen</button>
        </form>
        <ul v-if="rows.length" class="divide-y divide-gray-200 dark:divide-gray-800">
          <li v-for="s in rows" :key="s.id" class="flex flex-wrap items-center justify-between gap-2 py-1.5" data-testid="history-row">
            <span>{{ formatDateTime(s.at) }}</span>
            <span class="text-right tabular-nums">
              <span class="font-medium">bezahlt {{ formatEUR(s.paidEUR ?? s.dueEUR ?? s.amountEUR) }}</span>
              <span v-if="s.dueEUR !== undefined && Math.abs((s.paidEUR ?? s.dueEUR) - s.dueEUR) >= 0.005" class="block text-xs text-gray-500 dark:text-gray-400">
                fällig {{ formatEUR(s.dueEUR) }}
              </span>
            </span>
            <button type="button" :disabled="busy" class="btn-danger" @click="remove(s.id, s.at)">Löschen</button>
          </li>
        </ul>
        <p v-else-if="data" class="text-gray-400">Noch keine Abrechnungen.</p>
      </div>
    </details>
    <p v-if="error" role="alert" class="alert-error">{{ error }}</p>
  </div>
</template>
