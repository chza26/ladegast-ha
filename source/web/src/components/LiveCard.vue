<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import type { Live } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'

// Live charging state (OCPP guests). Refreshes every 30 s while shown and
// stays hidden when the car is not charging.
const props = defineProps<{ load: () => Promise<Live>; intervalMs?: number }>()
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

const time = new Intl.DateTimeFormat('de-DE', { hour: '2-digit', minute: '2-digit' })
const since = (iso?: string) => (iso ? time.format(new Date(iso)) : '')
const kw = (v: number) => new Intl.NumberFormat('de-DE', { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(v)

onMounted(() => {
  void refresh()
  timer = setInterval(refresh, props.intervalMs ?? 30_000)
})
onUnmounted(() => clearInterval(timer))
</script>

<template>
  <section
    v-if="live?.charging"
    data-testid="live-card"
    class="mb-6 flex flex-wrap items-center gap-x-6 gap-y-2 rounded-2xl border border-emerald-300 bg-emerald-50 p-4 shadow-sm dark:border-emerald-800 dark:bg-emerald-950/30"
  >
    <p class="flex items-center gap-2 text-sm font-bold tracking-wide text-emerald-700 uppercase dark:text-emerald-400">
      <span class="relative flex size-2.5">
        <span class="absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-75"></span>
        <span class="relative inline-flex size-2.5 rounded-full bg-emerald-500"></span>
      </span>
      Lädt gerade
    </p>
    <dl class="flex flex-wrap gap-x-6 gap-y-1 text-sm">
      <div class="flex gap-1.5"><dt class="text-gray-500 dark:text-gray-400">seit</dt><dd class="font-semibold">{{ since(live.since) }} Uhr</dd></div>
      <div class="flex gap-1.5"><dt class="text-gray-500 dark:text-gray-400">Leistung</dt><dd class="font-semibold">{{ kw(live.powerKW) }} kW</dd></div>
      <div class="flex gap-1.5"><dt class="text-gray-500 dark:text-gray-400">geladen</dt><dd class="font-semibold">{{ formatKWhValue(live.kWh) }} kWh</dd></div>
      <div class="flex gap-1.5"><dt class="text-gray-500 dark:text-gray-400">bisher</dt><dd class="font-semibold">{{ formatEUR(live.costEUR) }}</dd></div>
    </dl>
  </section>
</template>
