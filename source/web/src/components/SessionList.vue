<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { SessionView, Settlement } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'

// Charging sessions as cards, grouped by month (newest first). Each card has
// a bar showing the solar / grid / night split. Older months are collapsed
// to one line with their total and payment state.
const props = defineProps<{
  sessions: SessionView[]
  /** Settlements inside the shown range: drawn as markers between the sessions. */
  settlements?: Settlement[]
  /** All settlements of the guest: decide whether a month is paid. */
  allSettlements?: Settlement[]
}>()

type Item = { kind: 'session'; at: string; s: SessionView } | { kind: 'settlement'; at: string; st: Settlement }
type Month = { key: string; label: string; items: Item[]; kWh: number; costEUR: number; state: 'paid' | 'partly' | 'open' | 'none' }

const monthLabel = new Intl.DateTimeFormat('de-DE', { month: 'long', year: 'numeric' })
const dayLabel = new Intl.DateTimeFormat('de-DE', { weekday: 'short', day: '2-digit', month: '2-digit' })
const timeLabel = new Intl.DateTimeFormat('de-DE', { hour: '2-digit', minute: '2-digit' })

const ms = (iso: string) => new Date(iso).getTime()
const keyOf = (iso: string) => {
  const d = new Date(iso)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

// Everything up to the latest settlement counts as paid.
const paidUntil = computed(() => Math.max(0, ...(props.allSettlements ?? props.settlements ?? []).map((s) => ms(s.at))))

const months = computed<Month[]>(() => {
  const byKey = new Map<string, Month>()
  const month = (iso: string) => {
    const key = keyOf(iso)
    let m = byKey.get(key)
    if (!m) {
      m = { key, label: monthLabel.format(new Date(iso)), items: [], kWh: 0, costEUR: 0, state: 'none' }
      byKey.set(key, m)
    }
    return m
  }
  for (const s of props.sessions) {
    const m = month(s.created)
    m.items.push({ kind: 'session', at: s.created, s })
    m.kWh += s.chargedKWh
    m.costEUR += s.costEUR
  }
  for (const st of props.settlements ?? []) month(st.at).items.push({ kind: 'settlement', at: st.at, st })

  const list = [...byKey.values()].sort((a, b) => (a.key < b.key ? 1 : -1))
  for (const m of list) {
    // Newest first; a settlement sorts above sessions of the same instant.
    m.items.sort((a, b) => ms(b.at) - ms(a.at) || (a.kind === 'settlement' ? -1 : 1))
    const sessions = m.items.filter((i): i is Extract<Item, { kind: 'session' }> => i.kind === 'session')
    const paid = sessions.filter((i) => !i.s.running && ms(i.at) < paidUntil.value).length
    m.state = sessions.length === 0 ? 'none' : paid === sessions.length ? 'paid' : paid > 0 ? 'partly' : 'open'
  }
  return list
})

// The newest month starts open; the others collapsed.
const openKeys = ref(new Set<string>())
watch(
  () => months.value[0]?.key,
  (k) => {
    openKeys.value = new Set(k ? [k] : [])
  },
  { immediate: true },
)
function toggle(key: string) {
  const next = new Set(openKeys.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  openKeys.value = next
}

const kwh = (v: number) => `${formatKWhValue(v)} kWh`
/** Bar widths in percent: solar, grid at day rate, night. */
function split(s: SessionView) {
  const night = s.nightKWh ?? 0
  const total = s.solarKWh + s.gridKWh || 1
  return { solar: (s.solarKWh / total) * 100, grid: ((s.gridKWh - night) / total) * 100, night: (night / total) * 100 }
}

const stateText: Record<Month['state'], string> = { paid: '✓ bezahlt', partly: 'teilweise bezahlt', open: 'offen', none: '' }
const stateClass: Record<Month['state'], string> = {
  paid: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-300',
  partly: 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300',
  open: 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-300',
  none: 'hidden',
}
</script>

<template>
  <div>
    <p v-if="months.length === 0" class="py-6 text-center text-sm text-gray-500 dark:text-gray-400">Keine Ladevorgänge</p>
    <div class="space-y-3">
      <section v-for="m in months" :key="m.key" data-testid="month" class="overflow-hidden rounded-xl border border-gray-200 dark:border-gray-800">
        <button
          type="button"
          class="flex w-full flex-wrap items-center justify-between gap-x-3 gap-y-1 bg-gray-50 px-3 py-2.5 text-left dark:bg-gray-950/60"
          :aria-expanded="openKeys.has(m.key)"
          @click="toggle(m.key)"
        >
          <span class="flex items-center gap-2 font-bold">
            <span aria-hidden="true" class="inline-block text-xs text-gray-400 transition-transform" :class="openKeys.has(m.key) ? 'rotate-90' : ''">▸</span>
            {{ m.label }}
          </span>
          <span class="flex items-center gap-2 text-sm tabular-nums">
            <span class="text-gray-500 dark:text-gray-400">{{ kwh(m.kWh) }}</span>
            <span class="font-semibold" data-testid="month-total">{{ formatEUR(m.costEUR) }}</span>
            <span v-if="m.state !== 'none'" data-testid="month-state" class="rounded px-1.5 py-0.5 text-xs font-bold" :class="stateClass[m.state]">{{ stateText[m.state] }}</span>
          </span>
        </button>
        <ul v-if="openKeys.has(m.key)" class="divide-y divide-gray-100 dark:divide-gray-800">
          <template v-for="(it, i) in m.items" :key="i">
            <li
              v-if="it.kind === 'settlement'"
              data-testid="settlement-row"
              class="flex items-center justify-between gap-3 bg-emerald-50 px-3 py-2 text-sm font-semibold text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-400"
            >
              <span>✓ Abgerechnet am {{ dayLabel.format(new Date(it.st.at)) }}</span>
              <span class="tabular-nums">{{ kwh(it.st.chargedKWh) }} · {{ formatEUR(it.st.amountEUR) }}</span>
            </li>
            <li v-else data-testid="session" class="px-3 py-2.5">
              <div class="flex items-baseline justify-between gap-3">
                <span class="text-sm">
                  <span class="font-semibold">{{ dayLabel.format(new Date(it.s.created)) }}</span>
                  <span class="text-gray-500 dark:text-gray-400"> · {{ timeLabel.format(new Date(it.s.created)) }}</span>
                  <span v-if="it.s.running" data-testid="running" class="ml-1.5 rounded bg-emerald-100 px-1 text-[10px] font-bold text-emerald-700 uppercase dark:bg-emerald-900/50 dark:text-emerald-300">läuft</span>
                  <span v-if="it.s.manual" data-testid="manual" class="ml-1.5 rounded bg-gray-100 px-1 text-[10px] font-bold text-gray-600 uppercase dark:bg-gray-800 dark:text-gray-300" title="Von Hand nachgetragen">✎ nachgetragen</span>
                  <span v-else-if="it.s.corrected" data-testid="corrected" class="ml-1.5 rounded bg-gray-100 px-1 text-[10px] font-bold text-gray-600 uppercase dark:bg-gray-800 dark:text-gray-300" title="Von Hand korrigiert">✎ korrigiert</span>
                </span>
                <span class="text-sm whitespace-nowrap tabular-nums">
                  <span class="text-gray-500 dark:text-gray-400">{{ kwh(it.s.chargedKWh) }}</span>
                  <span class="ml-2 font-bold">{{ formatEUR(it.s.costEUR) }}</span>
                </span>
              </div>
              <template v-if="it.s.manual || it.s.corrected">
                <div class="mt-1.5 h-2 rounded-full bg-gray-300 dark:bg-gray-700" data-testid="split-bar" aria-hidden="true"></div>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Pauschalpreis, ohne Aufteilung Sonne/Netz</p>
              </template>
              <template v-else>
                <div class="mt-1.5 flex h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-800" data-testid="split-bar" aria-hidden="true">
                  <div class="bg-amber-400" :style="{ width: `${split(it.s).solar}%` }"></div>
                  <div class="bg-slate-500 dark:bg-slate-400" :style="{ width: `${split(it.s).grid}%` }"></div>
                  <div class="bg-violet-600" :style="{ width: `${split(it.s).night}%` }"></div>
                </div>
                <p class="mt-1 flex flex-wrap gap-x-3 text-xs text-gray-500 tabular-nums dark:text-gray-400">
                  <span v-if="it.s.solarKWh > 0.005"><span class="mr-1 inline-block size-2 rounded-full bg-amber-400"></span>Sonne {{ kwh(it.s.solarKWh) }}</span>
                  <span v-if="it.s.gridKWh - (it.s.nightKWh ?? 0) > 0.005"><span class="mr-1 inline-block size-2 rounded-full bg-slate-500 dark:bg-slate-400"></span>Netz {{ kwh(it.s.gridKWh - (it.s.nightKWh ?? 0)) }}</span>
                  <span v-if="(it.s.nightKWh ?? 0) > 0.005"><span class="mr-1 inline-block size-2 rounded-full bg-violet-600"></span>Nacht {{ kwh(it.s.nightKWh ?? 0) }}</span>
                </p>
              </template>
            </li>
          </template>
        </ul>
      </section>
    </div>
  </div>
</template>
