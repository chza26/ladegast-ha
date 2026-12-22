<script setup lang="ts">
import { computed, ref } from 'vue'
import type { PaymentActions, SessionView, Settlements } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'

// The first thing a guest sees: what is still to pay. With payment actions
// (guest view) it also offers "Ich habe überwiesen".
const props = defineProps<{ data: Settlements; sessions: SessionView[]; payment?: PaymentActions }>()
const emit = defineEmits<{ changed: [] }>()

const date = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })

const owes = computed(() => props.data.open.amountEUR >= 0.005)
const credit = computed(() => props.data.open.amountEUR <= -0.005)
const carry = computed(() => props.data.open.carryEUR ?? 0)
const since = computed(() => (props.data.open.since ? new Date(props.data.open.since) : null))
const openCount = computed(
  () => props.sessions.filter((s) => !since.value || new Date(s.created).getTime() >= since.value.getTime()).length,
)
const report = computed(() => props.data.paymentReport ?? null)
const pending = computed(() => !!report.value && !report.value.rejectedAt)
const rejected = computed(() => !!report.value?.rejectedAt)
const dayMonth = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit' })

const confirmOpen = ref(false)
const busy = ref(false)
const error = ref('')

async function run(action: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action()
    confirmOpen.value = false
    emit('changed')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Das hat nicht geklappt.'
  } finally {
    busy.value = false
  }
}

const lastPaid = computed(() => {
  const list = props.data.settlements ?? []
  return list.length ? list[list.length - 1] : null
})
</script>

<template>
  <section
    data-testid="open-hero"
    class="rounded-2xl border p-5 shadow-sm sm:p-6"
    :class="
      owes
        ? 'border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900'
        : 'border-emerald-200 bg-emerald-50 dark:border-emerald-900 dark:bg-emerald-950/30'
    "
  >
    <template v-if="owes">
      <p class="text-xs font-bold tracking-wide text-gray-500 uppercase dark:text-gray-400">Offen</p>
      <p class="mt-1 text-4xl font-extrabold tabular-nums sm:text-5xl" data-testid="open-amount">{{ formatEUR(data.open.amountEUR) }}</p>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        <template v-if="since">seit {{ date.format(since) }} · </template>
        {{ openCount }} {{ openCount === 1 ? 'Ladung' : 'Ladungen' }} · {{ formatKWhValue(data.open.chargedKWh) }} kWh
      </p>
      <p v-if="Math.abs(carry) >= 0.005" class="mt-1 text-sm text-gray-500 dark:text-gray-400" data-testid="carry">
        {{ carry > 0 ? `inkl. ${formatEUR(carry)} Rest aus deiner letzten Zahlung` : `abzgl. ${formatEUR(-carry)} Guthaben` }}
      </p>

      <div
        v-if="pending"
        class="mt-4 rounded-xl border border-amber-300 bg-amber-50 px-3.5 py-3 text-sm text-amber-800 dark:border-amber-700 dark:bg-amber-950/40 dark:text-amber-200"
        data-testid="payment-pending"
      >
        <p class="font-semibold">⏳ Überweisung über {{ formatEUR(report!.amountEUR) }} gemeldet am {{ dayMonth.format(new Date(report!.reportedAt)) }}</p>
        <p class="mt-0.5">
          Wartet auf Bestätigung durch den Gastgeber.
          <button v-if="payment" type="button" class="underline" :disabled="busy" @click="run(payment.withdraw)">Zurückziehen</button>
        </p>
      </div>
      <template v-else-if="payment">
        <div
          v-if="rejected"
          class="mt-4 rounded-xl border border-red-200 bg-red-50 px-3.5 py-3 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/40 dark:text-red-300"
          data-testid="payment-rejected"
        >
          Deine Überweisung vom {{ dayMonth.format(new Date(report!.reportedAt)) }} ist laut Gastgeber noch nicht angekommen.
        </div>
        <button
          type="button"
          class="mt-4 w-full rounded-xl border-2 border-indigo-600 bg-white px-4 py-3 text-base font-extrabold text-indigo-600 transition-colors hover:bg-indigo-50 dark:border-indigo-400 dark:bg-transparent dark:text-indigo-300 dark:hover:bg-indigo-950/40"
          data-testid="report-payment"
          @click="confirmOpen = true"
        >
          ✓ {{ rejected ? 'Erneut melden' : 'Ich habe überwiesen' }}
        </button>
      </template>
      <p v-if="error" role="alert" class="alert-error mt-3">{{ error }}</p>
    </template>
    <template v-else-if="credit">
      <p class="text-xs font-bold tracking-wide text-emerald-700 uppercase dark:text-emerald-400">Guthaben</p>
      <p class="mt-1 text-4xl font-extrabold text-emerald-700 tabular-nums sm:text-5xl dark:text-emerald-400" data-testid="credit-amount">
        {{ formatEUR(-data.open.amountEUR) }}
      </p>
      <p class="mt-2 text-sm text-emerald-700/80 dark:text-emerald-400/80">wird mit deinen nächsten Ladungen verrechnet</p>
    </template>
    <template v-else>
      <p class="text-2xl font-extrabold text-emerald-700 sm:text-3xl dark:text-emerald-400">✓ Alles bezahlt</p>
      <p v-if="lastPaid" class="mt-1 text-sm text-emerald-700/80 dark:text-emerald-400/80">
        Zuletzt abgerechnet am {{ date.format(new Date(lastPaid.at)) }}: {{ formatEUR(lastPaid.amountEUR) }}
      </p>
    </template>
  </section>

  <Teleport to="body">
    <div
      v-if="confirmOpen && payment"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/45 p-6"
      @click.self="confirmOpen = false"
    >
      <div role="dialog" aria-modal="true" aria-labelledby="report-title" class="w-full max-w-sm rounded-2xl bg-white p-5 shadow-xl dark:bg-gray-900" data-testid="report-dialog">
        <p id="report-title" class="text-lg font-extrabold">Überweisung melden?</p>
        <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-gray-300">
          Du hast <b>{{ formatEUR(data.open.amountEUR) }}</b> überwiesen? Wir geben dem Gastgeber Bescheid. Sobald das Geld angekommen
          ist, bestätigt er die Zahlung.
        </p>
        <p v-if="error" role="alert" class="alert-error mt-3">{{ error }}</p>
        <div class="mt-5 flex gap-2.5">
          <button type="button" class="btn-outline flex-1" :disabled="busy" @click="confirmOpen = false">Abbrechen</button>
          <button type="button" class="btn-primary flex-1" :disabled="busy" data-testid="report-confirm" @click="run(payment.report)">
            {{ busy ? 'Melde …' : 'Ja, melden' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
