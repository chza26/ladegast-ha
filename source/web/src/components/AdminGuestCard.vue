<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { Guest, Settlements } from '../lib/types'
import { createSettlement, rejectPaymentReport, viewAsSettlements } from '../lib/api'
import { formatEUR } from '../lib/format'
import AdminGuestDialog from './AdminGuestDialog.vue'
import PayForm from './PayForm.vue'

const props = defineProps<{ guest: Guest; charging?: boolean }>()
const emit = defineEmits<{
  updated: [guest: Guest]
  regenerated: [link: string]
  deleted: [guest: Guest]
  /** Billing changed here (paid, report answered): the list reloads. */
  changed: []
}>()

const open = ref(false)

// Open amount since the last settlement; "Bezahlt" settles everything up to now.
const billing = ref<Settlements | null>(null)
const billingError = ref(false)
const paying = ref(false)

async function loadBilling() {
  try {
    billing.value = await viewAsSettlements(props.guest.id)
    billingError.value = false
  } catch {
    billingError.value = true
  }
}

const owes = () => (billing.value?.open.amountEUR ?? 0) >= 0.005
const credit = () => (billing.value?.open.amountEUR ?? 0) <= -0.005
const lastPaid = () => {
  const list = billing.value?.settlements ?? []
  return list.length ? new Date(list[list.length - 1].at) : null
}
const shortDate = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: '2-digit' })

const payOpen = ref(false)

// "Ich habe überwiesen" from the guest, waiting for confirmation.
const report = computed(() => {
  const r = billing.value?.paymentReport ?? props.guest.paymentReport
  return r && !r.rejectedAt ? r : null
})
const dayMonth = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit' })
// The list reloads guests after a report was answered elsewhere (banner).
watch(
  () => JSON.stringify(props.guest.paymentReport ?? null),
  () => void loadBilling(),
)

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

async function markPaid(paidEUR: number) {
  paying.value = true
  try {
    await createSettlement(props.guest.id, new Date().toISOString(), paidEUR)
    payOpen.value = false
    await loadBilling()
    emit('changed')
  } catch (e) {
    window.alert(e instanceof Error ? e.message : 'Abrechnung fehlgeschlagen')
  } finally {
    paying.value = false
  }
}

function closeDialog() {
  open.value = false
  void loadBilling() // settlements may have changed in the dialog
}

onMounted(loadBilling)
const rate = (v: number) => new Intl.NumberFormat('de-DE', { minimumFractionDigits: 2, maximumFractionDigits: 4 }).format(v)
</script>

<template>
  <article
    data-testid="guest-card"
    class="flex cursor-pointer flex-col gap-3 rounded-2xl border p-4 transition-colors hover:bg-gray-50 dark:hover:bg-gray-950/50"
    :class="
      report
        ? 'border-amber-300 ring-1 ring-amber-300 dark:border-amber-700 dark:ring-amber-700'
        : 'border-gray-200 hover:border-gray-300 dark:border-gray-800 dark:hover:border-gray-700'
    "
    @click="open = true"
  >
    <div class="flex items-start justify-between gap-2">
      <div class="min-w-0">
        <h3 class="flex items-center gap-2 text-lg font-bold">
          <span class="truncate">{{ guest.name }}</span>
          <span v-if="charging" data-testid="charging-dot" class="relative flex size-2.5 shrink-0" title="Lädt gerade">
            <span class="absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-75"></span>
            <span class="relative inline-flex size-2.5 rounded-full bg-emerald-500"></span>
          </span>
        </h3>
        <p class="mt-0.5 flex flex-wrap items-center gap-1.5 text-sm text-gray-500 dark:text-gray-400">
          <template v-if="guest.dataSource === 'ocpp'">
            <span class="rounded bg-sky-100 px-1.5 py-0.5 text-xs font-bold text-sky-700 dark:bg-sky-900/50 dark:text-sky-300" title="Ladevorgänge von der Wallbox (OCPP)">Wallbox</span>
            <span class="font-mono text-xs">{{ (guest.rfidTags ?? []).join(', ') || 'keine Karte' }}</span>
          </template>
          <template v-else>{{ guest.vehicleName }}</template>
          <span v-if="guest.priceSource === 'evcc' && guest.dataSource !== 'ocpp'" class="rounded bg-indigo-100 px-1.5 py-0.5 text-xs font-bold text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-300" title="Abrechnung mit EVCC-Preis">EVCC-Preis</span>
        </p>
      </div>
      <div class="flex shrink-0 gap-1.5">
        <RouterLink
          :to="`/admin/view-as/${guest.id}`"
          class="btn-outline !px-2.5"
          :aria-label="`Ansehen als ${guest.name}`"
          :title="`Ansehen als ${guest.name}`"
          @click.stop
        >
          <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" />
            <circle cx="12" cy="12" r="3" />
          </svg>
        </RouterLink>
        <button type="button" class="btn-outline !px-2.5" :aria-label="`${guest.name} bearbeiten`" :title="`${guest.name} bearbeiten`" @click.stop="open = true">✎</button>
      </div>
    </div>

    <p class="flex flex-wrap gap-x-3 text-xs text-gray-500 tabular-nums dark:text-gray-400" data-testid="rates">
      <span><span class="mr-1 inline-block size-2 rounded-full bg-amber-400"></span>{{ rate(guest.rateSolarPerKWh) }}</span>
      <span><span class="mr-1 inline-block size-2 rounded-full bg-slate-500 dark:bg-slate-400"></span>{{ rate(guest.rateGridPerKWh) }}</span>
      <span><span class="mr-1 inline-block size-2 rounded-full bg-violet-600"></span>{{ rate(guest.rateNightPerKWh ?? 0) }}</span>
      <span>€/kWh</span>
    </p>

    <div class="mt-auto flex flex-wrap items-end justify-between gap-2 border-t border-gray-100 pt-3 dark:border-gray-800" data-testid="open-amount">
      <span v-if="billingError" class="text-sm text-gray-400" title="Offener Betrag nicht verfügbar">Offen: –</span>
      <span v-else-if="!billing" class="text-sm text-gray-400">…</span>
      <template v-else-if="owes()">
        <span>
          <span class="block text-xs font-bold tracking-wide text-gray-400 uppercase">Offen</span>
          <span class="text-2xl font-extrabold tabular-nums">{{ formatEUR(billing.open.amountEUR) }}</span>
        </span>
        <button
          v-if="!payOpen && !report"
          type="button"
          class="btn-primary"
          :aria-label="`${guest.name}: offenen Betrag als bezahlt markieren`"
          @click.stop="payOpen = true"
        >
          ✓ Bezahlt
        </button>
        <div v-if="report && !payOpen" class="w-full space-y-2" data-testid="payment-report" @click.stop>
          <p class="inline-block rounded-full bg-amber-100 px-2.5 py-1 text-xs font-bold text-amber-800 dark:bg-amber-900/50 dark:text-amber-200">
            ⏳ {{ formatEUR(report.amountEUR) }} als überwiesen gemeldet am {{ dayMonth.format(new Date(report.reportedAt)) }}
          </p>
          <div class="flex flex-wrap gap-2">
            <button type="button" class="btn-primary" :disabled="paying" data-testid="confirm-report" @click="markPaid(report.amountEUR)">✓ Eingang bestätigen</button>
            <button type="button" class="btn-outline" :disabled="paying" @click="payOpen = true">Anderer Betrag</button>
            <button type="button" class="btn-outline" :disabled="paying" data-testid="reject-report" @click="rejectReport">Nicht erhalten</button>
          </div>
        </div>
        <PayForm v-if="payOpen" class="w-full" :dueEUR="billing.open.amountEUR" :busy="paying" @confirm="markPaid" @cancel="payOpen = false" />
      </template>
      <span v-else-if="credit()" class="text-sm font-semibold text-emerald-700 dark:text-emerald-400">
        Guthaben {{ formatEUR(-billing.open.amountEUR) }}
      </span>
      <span v-else class="text-sm font-semibold text-emerald-700 dark:text-emerald-400">
        ✓ {{ lastPaid() ? `bezahlt am ${shortDate.format(lastPaid()!)}` : 'nichts offen' }}
      </span>
    </div>
  </article>
  <Teleport to="body">
    <AdminGuestDialog
      v-if="open"
      :guest="guest"
      @close="closeDialog"
      @updated="emit('updated', $event)"
      @regenerated="emit('regenerated', $event)"
      @deleted="emit('deleted', $event)"
    />
  </Teleport>
</template>
