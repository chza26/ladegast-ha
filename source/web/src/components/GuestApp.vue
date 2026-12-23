<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { cachedSessions, clearSessionCache } from '../lib/sessionCache'
import { bucketize, filterSessions, granularityFor, rangeFor, shiftRange, type Range } from '../lib/range'
import type { GuestInfo, Live, PaymentActions, SessionView, Settlements } from '../lib/types'
import { formatEUR, formatKWhValue } from '../lib/format'
import LiveCard from './LiveCard.vue'
import OpenHero from './OpenHero.vue'
import SessionRows from './SessionRows.vue'
import UsageChart from './UsageChart.vue'

// The guest's page in four areas (Start · Ladungen · Abrechnungen · Info),
// switched with a tab bar at the bottom. Also used for the admin's
// "Ansicht als …" (then without logout and payment actions).
const props = defineProps<{
  guest: GuestInfo
  cacheKey: string
  loadSessions: () => Promise<SessionView[]>
  loadSettlements: () => Promise<Settlements>
  loadLive?: () => Promise<Live>
  payment?: PaymentActions
  logout?: () => void
}>()

type Tab = 'start' | 'ladungen' | 'abrechnungen' | 'info'
const TABS: { id: Tab; label: string; icon: string }[] = [
  { id: 'start', label: 'Start', icon: '🏠' },
  { id: 'ladungen', label: 'Ladungen', icon: '⚡' },
  { id: 'abrechnungen', label: 'Abrechnungen', icon: '🧾' },
  { id: 'info', label: 'Info', icon: 'ℹ️' },
]
const fromHash = (): Tab => {
  const h = window.location.hash.slice(1)
  return (TABS.find((t) => t.id === h)?.id ?? 'start') as Tab
}
const tab = ref<Tab>(fromHash())
watch(tab, (t) => {
  history.replaceState(history.state, '', t === 'start' ? window.location.pathname + window.location.search : `#${t}`)
  window.scrollTo({ top: 0 })
})

// --- data ---
const sessions = ref<SessionView[]>([])
const settlements = ref<Settlements | null>(null)
const loading = ref(true)
const error = ref('')

async function loadAll(force = false) {
  if (force) clearSessionCache(props.cacheKey)
  try {
    sessions.value = await cachedSessions(props.cacheKey, props.loadSessions, { force })
    error.value = ''
  } catch (e) {
    if (!sessions.value.length) error.value = e instanceof Error ? e.message : 'Laden fehlgeschlagen'
  } finally {
    loading.value = false
  }
  await reloadSettlements()
}
async function reloadSettlements() {
  try {
    const data = await props.loadSettlements()
    settlements.value = { ...data, settlements: data.settlements ?? [] }
  } catch {
    /* the rest stays usable */
  }
}

// Refreshes itself: every 2 minutes and when the page comes back to front.
let timer: ReturnType<typeof setInterval> | undefined
const onVisible = () => {
  if (document.visibilityState === 'visible') void loadAll(true)
}
onMounted(() => {
  void loadAll()
  timer = setInterval(() => void loadAll(true), 120_000)
  document.addEventListener('visibilitychange', onVisible)
})
onUnmounted(() => {
  clearInterval(timer)
  document.removeEventListener('visibilitychange', onVisible)
})

// --- start ---
const now = new Date()
const monthName = new Intl.DateTimeFormat('de-DE', { month: 'long' })
const thisMonth = computed(() => {
  const s = filterSessions(sessions.value, rangeFor('month', new Date()))
  const kWh = s.reduce((a, x) => a + x.chargedKWh, 0)
  const solar = s.reduce((a, x) => a + x.solarKWh, 0)
  return { kWh, eur: s.reduce((a, x) => a + x.costEUR, 0), solarPct: kWh > 0 ? Math.round((solar / kWh) * 100) : 0 }
})
const typicalKWh = computed(() => {
  const done = sessions.value.filter((s) => !s.running && s.chargedKWh > 0.5).map((s) => s.chargedKWh)
  if (!done.length) return undefined
  done.sort((a, b) => a - b)
  return done[Math.floor(done.length / 2)]
})

// --- ladungen ---
const unit = ref<'month' | 'year'>('month')
const range = ref<Range>(rangeFor('month', now))
watch(unit, (u) => (range.value = rangeFor(u, new Date())))
const rangeLabel = computed(() =>
  unit.value === 'year'
    ? String(range.value.from.getFullYear())
    : new Intl.DateTimeFormat('de-DE', { month: 'long', year: 'numeric' }).format(range.value.from),
)
const isCurrent = computed(() => range.value.to.getTime() > Date.now())
const granularity = computed(() => (unit.value === 'year' ? 'month' : granularityFor(range.value)))
const inRange = computed(() => filterSessions(sessions.value, range.value))
const buckets = computed(() => bucketize(sessions.value, range.value, granularity.value))

// --- abrechnungen ---
const date = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })
const countBetween = (from: number, to: number) =>
  sessions.value.filter((s) => {
    const t = new Date(s.created).getTime()
    return t >= from && t < to
  }).length
const periods = computed(() => {
  const list = [...(settlements.value?.settlements ?? [])].sort((a, b) => new Date(a.at).getTime() - new Date(b.at).getTime())
  let prev = 0
  const rows = list.map((st) => {
    const at = new Date(st.at).getTime()
    const due = st.dueEUR ?? st.amountEUR
    const paid = st.paidEUR ?? due
    const diff = Math.round((paid - due) * 100) / 100
    const row = { id: st.id, label: `bis ${date.format(new Date(st.at))}`, count: countBetween(prev, at), kWh: st.chargedKWh, eur: st.amountEUR, paid, diff }
    prev = at
    return row
  })
  return rows.reverse()
})
const totals = computed(() => settlements.value?.total)
</script>

<template>
  <div class="mx-auto max-w-lg px-4 pt-4 pb-28">
    <slot name="header" />

    <p v-if="loading" class="py-10 text-center text-sm text-gray-400">Lade...</p>
    <p v-else-if="error" role="alert" class="alert-error">{{ error }}</p>

    <template v-else>
      <!-- START -->
      <section v-show="tab === 'start'" class="space-y-3" data-testid="tab-start">
        <LiveCard v-if="loadLive" :load="loadLive" :target-k-wh="typicalKWh" @finished="loadAll(true)" />
        <OpenHero v-if="settlements" :data="settlements" :sessions="sessions" :payment="payment" @changed="reloadSettlements" />
        <div class="flex items-center justify-between rounded-2xl bg-white px-4 py-3.5 text-sm shadow-sm dark:bg-gray-900" data-testid="month-line">
          <span class="text-gray-500 dark:text-gray-400">{{ monthName.format(now) }}</span>
          <span class="font-bold tabular-nums">
            {{ formatKWhValue(thisMonth.kWh) }} kWh · {{ formatEUR(thisMonth.eur) }}
            <span v-if="thisMonth.solarPct >= 5" class="ml-1 text-amber-600 dark:text-amber-400">☀ {{ thisMonth.solarPct }} %</span>
          </span>
        </div>
        <div class="rounded-2xl bg-white px-4 pt-4 pb-2 shadow-sm dark:bg-gray-900">
          <p class="text-xs font-bold tracking-wide text-gray-500 uppercase dark:text-gray-400">Letzte Ladungen</p>
          <SessionRows :sessions="sessions" :limit="3" />
          <button
            v-if="sessions.length"
            type="button"
            class="w-full border-t border-gray-100 py-3 text-sm font-bold text-indigo-600 dark:border-gray-800 dark:text-indigo-400"
            @click="tab = 'ladungen'"
          >
            Alle Ladungen →
          </button>
        </div>
      </section>

      <!-- LADUNGEN -->
      <section v-show="tab === 'ladungen'" class="space-y-3" data-testid="tab-ladungen">
        <h1 class="px-1 pt-1 text-2xl font-extrabold">Ladungen</h1>
        <div class="flex gap-1 rounded-xl bg-gray-200/70 p-1 dark:bg-gray-800" role="radiogroup">
          <button
            v-for="u in [{ id: 'month', label: 'Monat' }, { id: 'year', label: 'Jahr' }] as const"
            :key="u.id"
            type="button"
            role="radio"
            :aria-checked="unit === u.id"
            class="flex-1 rounded-lg py-1.5 text-sm font-bold"
            :class="unit === u.id ? 'bg-white shadow-sm dark:bg-gray-950' : 'text-gray-500 dark:text-gray-400'"
            @click="unit = u.id"
          >
            {{ u.label }}
          </button>
        </div>
        <div class="flex items-center justify-between rounded-2xl bg-white p-2 shadow-sm dark:bg-gray-900">
          <button type="button" class="size-10 rounded-xl bg-gray-100 text-lg dark:bg-gray-800" aria-label="Zurück" @click="range = shiftRange(range, -1)">‹</button>
          <span class="font-bold" data-testid="range-label">{{ rangeLabel }}</span>
          <button
            type="button"
            class="size-10 rounded-xl bg-gray-100 text-lg disabled:opacity-30 dark:bg-gray-800"
            aria-label="Weiter"
            :disabled="isCurrent"
            @click="range = shiftRange(range, 1)"
          >
            ›
          </button>
        </div>
        <div class="rounded-2xl bg-white p-4 shadow-sm dark:bg-gray-900">
          <UsageChart :buckets="buckets" :granularity="granularity" />
        </div>
        <div class="rounded-2xl bg-white px-4 py-1 shadow-sm dark:bg-gray-900">
          <SessionRows :sessions="inRange" />
        </div>
      </section>

      <!-- ABRECHNUNGEN -->
      <section v-show="tab === 'abrechnungen'" class="space-y-3" data-testid="tab-abrechnungen">
        <h1 class="px-1 pt-1 text-2xl font-extrabold">Abrechnungen</h1>
        <div v-if="totals && settlements" class="grid grid-cols-2 gap-2 rounded-2xl bg-white p-3 shadow-sm dark:bg-gray-900" data-testid="totals">
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-gray-950">
            <p class="text-lg font-extrabold tabular-nums">{{ formatKWhValue(totals.chargedKWh) }} kWh</p>
            <p class="text-xs text-gray-500 dark:text-gray-400">insgesamt geladen</p>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-gray-950">
            <p class="text-lg font-extrabold tabular-nums">{{ formatEUR(totals.costEUR) }}</p>
            <p class="text-xs text-gray-500 dark:text-gray-400">Kosten gesamt</p>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-gray-950">
            <p class="text-lg font-extrabold tabular-nums">{{ formatEUR(totals.paidEUR) }}</p>
            <p class="text-xs text-gray-500 dark:text-gray-400">bezahlt</p>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-gray-950">
            <p
              class="text-lg font-extrabold tabular-nums"
              :class="settlements.open.amountEUR >= 0.005 ? 'text-amber-700 dark:text-amber-400' : 'text-emerald-700 dark:text-emerald-400'"
            >
              {{ formatEUR(Math.abs(settlements.open.amountEUR)) }}
            </p>
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ settlements.open.amountEUR <= -0.005 ? 'Guthaben' : 'offen' }}</p>
          </div>
        </div>
        <ul v-if="settlements" class="divide-y divide-gray-100 rounded-2xl bg-white px-4 shadow-sm dark:divide-gray-800 dark:bg-gray-900" data-testid="periods">
          <li v-if="settlements.open.chargedKWh > 0 || settlements.open.amountEUR >= 0.005" class="flex items-center justify-between gap-3 py-3">
            <div>
              <p class="text-sm font-bold">{{ settlements.open.since ? `seit ${date.format(new Date(settlements.open.since))}` : 'bisher' }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ countBetween(settlements.open.since ? new Date(settlements.open.since).getTime() : 0, Infinity) }} Ladungen ·
                {{ formatKWhValue(settlements.open.chargedKWh) }} kWh
              </p>
            </div>
            <div class="text-right">
              <p class="font-extrabold tabular-nums">{{ formatEUR(settlements.open.amountEUR) }}</p>
              <span class="rounded-full bg-amber-100 px-2 py-0.5 text-[11px] font-bold text-amber-800 dark:bg-amber-900/50 dark:text-amber-200">
                {{ settlements.paymentReport && !settlements.paymentReport.rejectedAt ? 'gemeldet' : 'offen' }}
              </span>
            </div>
          </li>
          <li v-for="p in periods" :key="p.id" class="flex items-center justify-between gap-3 py-3" data-testid="period">
            <div>
              <p class="text-sm font-bold">{{ p.label }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ p.count }} {{ p.count === 1 ? 'Ladung' : 'Ladungen' }} · {{ formatKWhValue(p.kWh) }} kWh</p>
            </div>
            <div class="text-right">
              <p class="font-extrabold tabular-nums">{{ formatEUR(p.eur) }}</p>
              <span
                class="rounded-full px-2 py-0.5 text-[11px] font-bold"
                :class="
                  p.diff < -0.005
                    ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-200'
                    : 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-200'
                "
              >
                {{ p.diff < -0.005 ? `${formatEUR(-p.diff)} Rest` : p.diff > 0.005 ? `+${formatEUR(p.diff)} Guthaben` : 'bezahlt ✓' }}
              </span>
            </div>
          </li>
          <li v-if="!periods.length && !(settlements.open.chargedKWh > 0)" class="py-6 text-center text-sm text-gray-500 dark:text-gray-400">Noch keine Abrechnungen</li>
        </ul>
        <p class="px-6 text-center text-xs text-gray-500 dark:text-gray-400">Überweisungen bestätigt der Gastgeber, danach steht hier „bezahlt“.</p>
      </section>

      <!-- INFO -->
      <section v-show="tab === 'info'" class="space-y-3" data-testid="tab-info">
        <h1 class="px-1 pt-1 text-2xl font-extrabold">Info</h1>
        <div class="rounded-2xl bg-white p-4 shadow-sm dark:bg-gray-900" data-testid="price-info">
          <p class="text-xs font-bold tracking-wide text-gray-500 uppercase dark:text-gray-400">Deine Preise</p>
          <template v-if="guest.priceSource === 'evcc' && guest.dataSource !== 'ocpp'">
            <p class="mt-2 text-sm">Abgerechnet wird mit dem Strompreis aus EVCC zum Zeitpunkt der Ladung.</p>
          </template>
          <dl v-else class="mt-1 divide-y divide-gray-100 text-sm dark:divide-gray-800">
            <div class="flex justify-between py-2.5"><dt><span class="text-amber-500">☀</span> Sonnenstrom</dt><dd class="font-bold">{{ formatEUR(guest.rateSolarPerKWh) }} /kWh</dd></div>
            <div class="flex justify-between py-2.5"><dt>🔌 Netzstrom</dt><dd class="font-bold">{{ formatEUR(guest.rateGridPerKWh) }} /kWh</dd></div>
            <div v-if="(guest.rateNightPerKWh ?? 0) > 0" class="flex justify-between py-2.5" data-testid="price-night">
              <dt>🌙 Nachtstrom</dt><dd class="font-bold">{{ formatEUR(guest.rateNightPerKWh ?? 0) }} /kWh</dd>
            </div>
          </dl>
        </div>
        <div class="rounded-2xl bg-white p-4 shadow-sm dark:bg-gray-900">
          <p class="mb-1 text-xs font-bold tracking-wide text-gray-500 uppercase dark:text-gray-400">So lädst du</p>
          <ol class="space-y-2.5 text-sm">
            <li class="flex gap-3"><span class="step">1</span>Auto an die Wallbox anstecken</li>
            <li v-if="guest.hasCard || guest.dataSource === 'ocpp'" class="flex gap-3"><span class="step">2</span>Deine Karte an die Wallbox halten – auf der Startseite erscheint „Angemeldet“</li>
            <li v-else class="flex gap-3"><span class="step">2</span>Die Wallbox erkennt dein Auto – auf der Startseite erscheint „Angemeldet“</li>
            <li class="flex gap-3"><span class="step">3</span>Fertig: abstecken. Die Ladung erscheint hier automatisch.</li>
          </ol>
        </div>
        <button v-if="logout" type="button" class="w-full rounded-2xl border border-gray-200 bg-white py-3 text-sm font-bold text-gray-600 dark:border-gray-800 dark:bg-gray-900 dark:text-gray-300" @click="logout">
          Abmelden
        </button>
      </section>
    </template>

    <nav
      class="fixed inset-x-0 bottom-0 z-40 border-t border-gray-200 bg-white/95 pb-[env(safe-area-inset-bottom)] backdrop-blur dark:border-gray-800 dark:bg-gray-950/95"
      role="tablist"
      aria-label="Bereiche"
    >
      <div class="mx-auto flex max-w-lg">
        <button
          v-for="t in TABS"
          :key="t.id"
          type="button"
          role="tab"
          :aria-selected="tab === t.id"
          :data-testid="`tab-${t.id}-button`"
          class="flex flex-1 flex-col items-center gap-0.5 pt-2 pb-2.5 text-[11px] font-bold"
          :class="tab === t.id ? 'text-indigo-600 dark:text-indigo-400' : 'text-gray-400'"
          @click="tab = t.id"
        >
          <span class="text-xl leading-none" :class="tab === t.id ? '' : 'opacity-50 grayscale'" aria-hidden="true">{{ t.icon }}</span>
          {{ t.label }}
        </button>
      </div>
    </nav>
  </div>
</template>

<style scoped>
.step {
  display: grid;
  place-items: center;
  flex: none;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 9999px;
  font-size: 0.75rem;
  font-weight: 800;
  background: #dcfce7;
  color: #166534;
}
</style>
