<script setup lang="ts">
import { computed } from 'vue'
import type { SessionView } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'

// Charging sessions as compact rows (newest first): day, time, where the
// energy came from, cost and energy.
const props = defineProps<{ sessions: SessionView[]; limit?: number }>()

const day = new Intl.DateTimeFormat('de-DE', { weekday: 'short', day: '2-digit', month: '2-digit' })
const time = new Intl.DateTimeFormat('de-DE', { hour: '2-digit', minute: '2-digit' })

const rows = computed(() => {
  const sorted = [...props.sessions].sort((a, b) => new Date(b.created).getTime() - new Date(a.created).getTime())
  return props.limit ? sorted.slice(0, props.limit) : sorted
})

const period = (s: SessionView) => {
  const from = time.format(new Date(s.created))
  if (s.running || !s.finished || s.finished.startsWith('0001')) return `ab ${from}`
  return `${from}–${time.format(new Date(s.finished))}`
}

/** Where the energy came from, in one word. */
function source(s: SessionView): { text: string; cls: string } {
  if (s.manual || s.corrected) return { text: 'Pauschalpreis', cls: 'text-gray-500 dark:text-gray-400' }
  const total = s.chargedKWh || 1
  const solar = Math.round((s.solarKWh / total) * 100)
  const night = s.nightKWh ?? 0
  if (solar >= 5) return { text: `☀ ${solar} %`, cls: 'font-semibold text-amber-600 dark:text-amber-400' }
  if (night >= s.gridKWh / 2 && night > 0) return { text: '🌙 Nacht', cls: 'text-violet-700 dark:text-violet-300' }
  return { text: 'Netz', cls: 'text-gray-500 dark:text-gray-400' }
}
</script>

<template>
  <ul class="divide-y divide-gray-100 dark:divide-gray-800" data-testid="session-rows">
    <li v-if="rows.length === 0" class="py-6 text-center text-sm text-gray-500 dark:text-gray-400">Keine Ladungen</li>
    <li v-for="(s, i) in rows" :key="s.key ?? `${s.created}-${i}`" class="flex items-center justify-between gap-3 py-3" data-testid="session">
      <div class="min-w-0">
        <p class="text-sm font-bold">
          {{ day.format(new Date(s.created)) }}
          <span v-if="s.running" data-testid="running" class="ml-1 rounded bg-emerald-100 px-1 text-[10px] font-bold text-emerald-700 uppercase dark:bg-emerald-900/50 dark:text-emerald-300">läuft</span>
          <span v-if="s.manual" data-testid="manual" class="ml-1 rounded bg-gray-100 px-1 text-[10px] font-bold text-gray-600 uppercase dark:bg-gray-800 dark:text-gray-300" title="Vom Gastgeber nachgetragen">✎ nachgetragen</span>
          <span v-else-if="s.corrected" data-testid="corrected" class="ml-1 rounded bg-gray-100 px-1 text-[10px] font-bold text-gray-600 uppercase dark:bg-gray-800 dark:text-gray-300" title="Vom Gastgeber korrigiert">✎ korrigiert</span>
        </p>
        <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
          {{ period(s) }} · <span :class="source(s).cls" data-testid="source">{{ source(s).text }}</span>
        </p>
      </div>
      <div class="text-right whitespace-nowrap tabular-nums">
        <p class="font-extrabold">{{ formatEUR(s.costEUR) }}</p>
        <p class="text-xs font-semibold text-gray-500 dark:text-gray-400">{{ formatKWhValue(s.chargedKWh) }} kWh</p>
      </div>
    </li>
  </ul>
</template>
