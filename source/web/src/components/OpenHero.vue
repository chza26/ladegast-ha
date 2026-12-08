<script setup lang="ts">
import { computed } from 'vue'
import type { SessionView, Settlements } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'

// The first thing a guest sees: what is still to pay.
const props = defineProps<{ data: Settlements; sessions: SessionView[] }>()

const date = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })

const owes = computed(() => props.data.open.amountEUR >= 0.005)
const credit = computed(() => props.data.open.amountEUR <= -0.005)
const carry = computed(() => props.data.open.carryEUR ?? 0)
const since = computed(() => (props.data.open.since ? new Date(props.data.open.since) : null))
const openCount = computed(
  () => props.sessions.filter((s) => !since.value || new Date(s.created).getTime() >= since.value.getTime()).length,
)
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
</template>
