<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import type { Live } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'

// Live charging state (OCPP guests) as a ring that fills with the energy
// charged so far, relative to the guest's typical session. Refreshes every
// 30 s and stays hidden when the car is not charging. Plugged in with the
// card recognized but no power yet (e.g. night tariff), it says so instead.
const props = defineProps<{ load: () => Promise<Live>; intervalMs?: number; targetKWh?: number }>()
const emit = defineEmits<{ finished: [] }>()

const live = ref<Live | null>(null)
let timer: ReturnType<typeof setInterval> | undefined

async function refresh() {
  try {
    const was = live.value?.charging
    live.value = await props.load()
    if (was && !live.value.charging) emit('finished') // let the page reload its totals
  } catch {
    // live data is optional; keep the last state
  }
}

const R = 42
const CIRC = 2 * Math.PI * R
const target = computed(() => (props.targetKWh && props.targetKWh > 1 ? props.targetKWh : 20))
const progress = computed(() => Math.min(1, (live.value?.kWh ?? 0) / target.value))

const time = new Intl.DateTimeFormat('de-DE', { hour: '2-digit', minute: '2-digit' })
const since = (iso?: string) => (iso ? time.format(new Date(iso)) : '')
const waitingText = computed(() => {
  const l = live.value
  if (!l) return ''
  const night = l.nightStart ? ` – mit Nachtstrom ab ${l.nightStart} Uhr` : ''
  switch (l.reason) {
    case 'car':
      return 'Das Auto nimmt gerade keinen Strom – der Akku ist voll oder im Auto ist eine Ladezeit eingestellt.'
    case 'plan':
      return 'Die Ladung startet nach dem Ladeplan.'
    case 'cheap':
      return `Die Ladung startet, sobald der Strom günstig ist${night}.`
    case 'pv':
      return `Die Ladung startet, sobald genug Sonnenstrom da ist${l.nightStart ? ` oder mit Nachtstrom ab ${l.nightStart} Uhr` : ''}.`
    default:
      return `Die Ladung startet, sobald die Wallbox freigibt${night}.`
  }
})
const kw = (v: number) => new Intl.NumberFormat('de-DE', { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(v)

onMounted(() => {
  void refresh()
  timer = setInterval(refresh, props.intervalMs ?? 30_000)
})
onUnmounted(() => clearInterval(timer))
</script>

<template>
  <section
    v-if="live?.waiting"
    data-testid="live-waiting"
    class="rounded-2xl border border-sky-200 bg-sky-50 p-4 text-sky-900 shadow-sm sm:p-5 dark:border-sky-900 dark:bg-sky-950/30 dark:text-sky-100"
  >
    <div class="flex items-center gap-3">
      <span class="text-3xl leading-none" aria-hidden="true">✅</span>
      <div>
        <p class="text-xs font-bold tracking-wide text-sky-700 uppercase dark:text-sky-300">Wallbox</p>
        <p class="text-xl font-extrabold">Angemeldet – {{ live.reason === 'car' ? 'Auto lädt gerade nicht' : 'wartet auf Ladebeginn' }}</p>
      </div>
    </div>
    <p class="mt-2 text-sm leading-relaxed">
      Dein Auto ist angesteckt und wurde erkannt<template v-if="live.since"> ({{ since(live.since) }} Uhr)</template>.
      {{ waitingText }}
    </p>
    <p v-if="live.kWh > 0.05" class="mt-1 text-sm font-semibold" data-testid="live-waiting-so-far">
      Bisher {{ formatKWhValue(live.kWh) }} kWh<template v-if="live.costEUR != null"> · {{ formatEUR(live.costEUR) }}</template>
    </p>
  </section>
  <section
    v-else-if="live?.charging"
    data-testid="live-card"
    class="flex items-center gap-5 rounded-2xl border border-emerald-300 bg-emerald-50 p-4 shadow-sm sm:p-5 dark:border-emerald-800 dark:bg-emerald-950/30"
  >
    <div class="relative size-28 shrink-0" :title="`Ring voll bei ${formatKWhValue(target)} kWh (deine übliche Ladung)`">
      <svg viewBox="0 0 100 100" class="size-full -rotate-90" aria-hidden="true">
        <circle cx="50" cy="50" :r="R" fill="none" stroke-width="9" class="stroke-emerald-200 dark:stroke-emerald-900" />
        <circle
          cx="50"
          cy="50"
          :r="R"
          fill="none"
          stroke-width="9"
          stroke-linecap="round"
          class="stroke-emerald-500 transition-[stroke-dashoffset] duration-700"
          :stroke-dasharray="CIRC"
          :stroke-dashoffset="CIRC * (1 - progress)"
          data-testid="live-ring"
        />
      </svg>
      <div class="absolute inset-0 flex flex-col items-center justify-center">
        <span class="text-2xl leading-none font-extrabold tabular-nums">{{ formatKWhValue(live.kWh) }}</span>
        <span class="text-xs text-gray-500 dark:text-gray-400">kWh</span>
      </div>
    </div>
    <div class="min-w-0">
      <p class="flex items-center gap-2 text-sm font-bold tracking-wide text-emerald-700 uppercase dark:text-emerald-400">
        <span class="relative flex size-2.5">
          <span class="absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-75"></span>
          <span class="relative inline-flex size-2.5 rounded-full bg-emerald-500"></span>
        </span>
        Lädt gerade
      </p>
      <p class="mt-1 text-3xl font-extrabold tabular-nums">{{ kw(live.powerKW) }} <span class="text-base font-semibold">kW</span></p>
      <dl class="mt-1 flex flex-wrap gap-x-4 text-sm">
        <div v-if="live.since" class="flex gap-1.5"><dt class="text-gray-500 dark:text-gray-400">seit</dt><dd class="font-semibold">{{ since(live.since) }} Uhr</dd></div>
        <div v-if="live.costEUR != null" class="flex gap-1.5" data-testid="live-cost"><dt class="text-gray-500 dark:text-gray-400">bisher</dt><dd class="font-semibold">{{ formatEUR(live.costEUR) }}</dd></div>
      </dl>
    </div>
  </section>
</template>
