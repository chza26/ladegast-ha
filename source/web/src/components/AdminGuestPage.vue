<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { Guest, SessionView, Settlements } from '../lib/types'
import { createSettlement, rejectPaymentReport, viewAsSessions, viewAsSettlements } from '../lib/api'
import { formatEUR, formatKWhValue } from '../lib/format'
import AdminGuestSettings from './AdminGuestSettings.vue'
import AdminSessionEditor from './AdminSessionEditor.vue'
import AdminSettlements from './AdminSettlements.vue'
import PayForm from './PayForm.vue'
import SessionRows from './SessionRows.vue'

// One guest on its own page: Übersicht · Ladungen · Abrechnungen · Einstellungen.
const props = defineProps<{ guest: Guest }>()
const emit = defineEmits<{
  back: []
  updated: [guest: Guest]
  regenerated: [link: string]
  deleted: [guest: Guest]
  /** Billing or sessions changed: the admin page reloads its numbers. */
  changed: []
}>()

type Seg = 'overview' | 'sessions' | 'billing' | 'settings'
const SEGS: { id: Seg; label: string; short: string }[] = [
  { id: 'overview', label: 'Übersicht', short: 'Übersicht' },
  { id: 'sessions', label: 'Ladungen', short: 'Ladungen' },
  { id: 'billing', label: 'Abrechnungen', short: 'Abrechn.' },
  { id: 'settings', label: 'Einstellungen', short: 'Einstell.' },
]
const seg = ref<Seg>('overview')

const billing = ref<Settlements | null>(null)
const billingError = ref(false)
const sessions = ref<SessionView[]>([])
const paying = ref(false)
const payOpen = ref(false)
const billingKey = ref(0)

async function loadBilling() {
  try {
    billing.value = await viewAsSettlements(props.guest.id)
    billingError.value = false
  } catch {
    billingError.value = true
  }
}
async function loadSessions() {
  try {
    sessions.value = (await viewAsSessions(props.guest.id)) ?? []
  } catch {
    /* overview stays usable */
  }
}
onMounted(() => {
  void loadBilling()
  void loadSessions()
})
// Coming back to the overview: amounts may have changed in another tab.
watch(seg, (s) => {
  if (s === 'overview') {
    void loadBilling()
    void loadSessions()
  }
})
watch(
  () => JSON.stringify(props.guest.paymentReport ?? null),
  () => void loadBilling(),
)

const open = computed(() => billing.value?.open.amountEUR ?? 0)
const report = computed(() => {
  const r = billing.value?.paymentReport ?? props.guest.paymentReport
  return r && !r.rejectedAt ? r : null
})
const date = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })
const dayMonth = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit' })
const openCount = computed(() => {
  const since = billing.value?.open.since ? new Date(billing.value.open.since).getTime() : 0
  return sessions.value.filter((s) => new Date(s.created).getTime() >= since).length
})
const lastPaid = computed(() => {
  const list = billing.value?.settlements ?? []
  return list.length ? new Date(list[list.length - 1].at) : null
})

const kind = computed(() =>
  props.guest.dataSource === 'ocpp'
    ? `Wallbox · ${(props.guest.rfidTags ?? []).join(', ') || 'keine Karte'}`
    : `EVCC · ${props.guest.vehicleName}${props.guest.rfidTags?.length ? ` · Karte ${props.guest.rfidTags.join(', ')}` : ''}`,
)

async function markPaid(paidEUR: number) {
  paying.value = true
  try {
    await createSettlement(props.guest.id, new Date().toISOString(), paidEUR)
    payOpen.value = false
    billingKey.value++
    await loadBilling()
    emit('changed')
  } catch (e) {
    window.alert(e instanceof Error ? e.message : 'Abrechnung fehlgeschlagen')
  } finally {
    paying.value = false
  }
}
async function rejectReport() {
  paying.value = true
  try {
    await rejectPaymentReport(props.guest.id)
    await loadBilling()
    emit('changed')
  } catch (e) {
    window.alert(e instanceof Error ? e.message : 'Das hat nicht geklappt')
  } finally {
    paying.value = false
  }
}
function onSessionsChanged() {
  billingKey.value++
  void loadBilling()
  void loadSessions()
  emit('changed')
}
</script>

<template>
  <div class="space-y-4" data-testid="guest-page">
    <div>
      <button type="button" class="text-sm font-bold text-indigo-600 dark:text-indigo-400" @click="emit('back')">‹ Gäste</button>
      <h1 class="mt-1 text-2xl font-extrabold">{{ guest.name }}</h1>
      <p class="mt-0.5 text-sm text-gray-500 dark:text-gray-400">{{ kind }}</p>
    </div>

    <div class="flex gap-1 rounded-xl bg-gray-200/70 p-1 dark:bg-gray-800" role="tablist">
      <button
        v-for="s in SEGS"
        :key="s.id"
        type="button"
        role="tab"
        :aria-selected="seg === s.id"
        :data-testid="`seg-${s.id}`"
        class="min-w-0 flex-1 rounded-lg px-1 py-1.5 text-xs font-bold sm:text-sm"
        :class="seg === s.id ? 'bg-white shadow-sm dark:bg-gray-950' : 'text-gray-500 dark:text-gray-400'"
        @click="seg = s.id"
      >
        <span class="sm:hidden">{{ s.short }}</span><span class="hidden sm:inline">{{ s.label }}</span>
      </button>
    </div>

    <!-- ÜBERSICHT -->
    <template v-if="seg === 'overview'">
      <section class="box" data-testid="guest-open">
        <p v-if="billingError" class="text-sm text-gray-400">Offener Betrag nicht verfügbar</p>
        <p v-else-if="!billing" class="text-sm text-gray-400">Lade...</p>
        <template v-else>
          <p class="label-caps">{{ open <= -0.005 ? 'Guthaben' : 'Offen' }}</p>
          <p
            class="mt-1 text-4xl font-extrabold tracking-tight tabular-nums"
            :class="open < 0.005 ? 'text-emerald-700 dark:text-emerald-400' : ''"
          >
            {{ formatEUR(Math.abs(open)) }}
          </p>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            <template v-if="open >= 0.005">
              {{ billing.open.since ? `seit ${date.format(new Date(billing.open.since))} · ` : '' }}{{ openCount }}
              {{ openCount === 1 ? 'Ladung' : 'Ladungen' }} · {{ formatKWhValue(billing.open.chargedKWh) }} kWh
            </template>
            <template v-else>✓ {{ lastPaid ? `bezahlt am ${date.format(lastPaid)}` : 'nichts offen' }}</template>
          </p>
          <div v-if="report && !payOpen" class="mt-3 space-y-2 rounded-xl bg-amber-50 p-3 dark:bg-amber-950/40" data-testid="payment-report">
            <p class="text-sm font-bold text-amber-900 dark:text-amber-200">
              💶 {{ formatEUR(report.amountEUR) }} als überwiesen gemeldet am {{ dayMonth.format(new Date(report.reportedAt)) }}
            </p>
            <div class="flex flex-wrap gap-2">
              <button type="button" class="btn-primary" :disabled="paying" data-testid="confirm-report" @click="markPaid(report.amountEUR)">✓ Eingang bestätigen</button>
              <button type="button" class="btn-outline" :disabled="paying" @click="payOpen = true">Anderer Betrag</button>
              <button type="button" class="btn-outline" :disabled="paying" data-testid="reject-report" @click="rejectReport">Nicht erhalten</button>
            </div>
          </div>
          <PayForm v-if="payOpen" class="mt-3" :due-e-u-r="open" :busy="paying" @confirm="markPaid" @cancel="payOpen = false" />
          <div v-if="!payOpen" class="mt-4 flex flex-wrap gap-2">
            <button v-if="open >= 0.005 && !report" type="button" class="btn-primary flex-1" data-testid="mark-paid" @click="payOpen = true">✓ Bezahlt</button>
            <RouterLink :to="`/admin/view-as/${guest.id}`" class="btn-outline flex-1 text-center">👁 Ansicht als Gast</RouterLink>
          </div>
        </template>
      </section>

      <section v-if="billing?.total" class="grid grid-cols-2 gap-3" data-testid="guest-totals">
        <div class="box !p-4">
          <p class="text-xl font-extrabold tabular-nums">{{ formatKWhValue(billing.total.chargedKWh) }} kWh</p>
          <p class="text-xs text-gray-500 dark:text-gray-400">insgesamt geladen</p>
        </div>
        <div class="box !p-4">
          <p class="text-xl font-extrabold tabular-nums">{{ formatEUR(billing.total.paidEUR) }}</p>
          <p class="text-xs text-gray-500 dark:text-gray-400">insgesamt bezahlt</p>
        </div>
      </section>

      <section class="box !pb-2">
        <p class="label-caps">Letzte Ladungen</p>
        <SessionRows :sessions="sessions" :limit="5" />
        <button type="button" class="w-full border-t border-gray-100 py-3 text-sm font-bold text-indigo-600 dark:border-gray-800 dark:text-indigo-400" @click="seg = 'sessions'">
          Ladungen bearbeiten oder nachtragen →
        </button>
      </section>
    </template>

    <section v-else-if="seg === 'sessions'" class="box">
      <AdminSessionEditor :guest="guest" @changed="onSessionsChanged" />
    </section>

    <section v-else-if="seg === 'billing'" class="box">
      <AdminSettlements :key="billingKey" :guest-id="guest.id" :guest-name="guest.name" />
    </section>

    <AdminGuestSettings
      v-else
      :guest="guest"
      @updated="emit('updated', $event)"
      @regenerated="emit('regenerated', $event)"
      @deleted="emit('deleted', $event)"
    />
  </div>
</template>
