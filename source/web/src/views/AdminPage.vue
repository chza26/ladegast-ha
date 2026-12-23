<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { adminLogout, createSettlement, listGuests, rejectPaymentReport, viewAsLive, viewAsSessions, viewAsSettlements } from '../lib/api'
import { formatEUR } from '../lib/format'
import { filterSessions, rangeFor } from '../lib/range'
import type { CreatedGuest, Guest, Live, SessionView, Settlements } from '../lib/types'
import AdminLogin from '../components/AdminLogin.vue'
import AdminGuestForm from '../components/AdminGuestForm.vue'
import AdminGuestPage from '../components/AdminGuestPage.vue'
import AdminPayments from '../components/AdminPayments.vue'
import AdminSettings from '../components/AdminSettings.vue'
import AdminOCPP from '../components/AdminOCPP.vue'
import AdminBackups from '../components/AdminBackups.vue'
import AdminUnassigned from '../components/AdminUnassigned.vue'
import UpdateNotice from '../components/UpdateNotice.vue'
import CopyButton from '../components/CopyButton.vue'
import BrandHeader from '../components/BrandHeader.vue'
import { runtime } from '../lib/runtime'

// Admin area in four sections (Übersicht · Gäste · Zahlungen · Einstellungen)
// plus a page per guest. The section lives in the URL hash, so the browser's
// back button and "Ansicht als" → Zurück land where you were.

// In Home Assistant's sidebar panel HA handles sign-in; no logout there.
const inPanel = runtime().ingress

type Section = 'uebersicht' | 'gaeste' | 'zahlungen' | 'einstellungen'
const SECTIONS: { id: Section; label: string; icon: string }[] = [
  { id: 'uebersicht', label: 'Übersicht', icon: '📋' },
  { id: 'gaeste', label: 'Gäste', icon: '👥' },
  { id: 'zahlungen', label: 'Zahlungen', icon: '💶' },
  { id: 'einstellungen', label: 'Einstellungen', icon: '⚙️' },
]
const hash = ref(window.location.hash.slice(1))
const onHash = () => {
  hash.value = window.location.hash.slice(1)
  window.scrollTo({ top: 0 })
}
const guestId = computed(() => (hash.value.startsWith('gast/') ? decodeURIComponent(hash.value.slice(5)) : ''))
const section = computed<Section>(() =>
  guestId.value ? 'gaeste' : (SECTIONS.find((s) => s.id === hash.value)?.id ?? 'uebersicht'),
)
function go(h: string) {
  if (window.location.hash.slice(1) === h) return
  window.location.hash = h
}

const checking = ref(true)
const authenticated = ref(false)
const guests = ref<Guest[]>([])
const error = ref('')
const lastCreated = ref<CreatedGuest | null>(null)
const createOpen = ref(false)
const notice = ref('')
const noticeLink = ref('')
const backupStale = ref(false)
const unassigned = ref(0)

// Per guest: open amount and settlements, sessions, live state.
const billing = ref<Record<string, Settlements>>({})
const sessions = ref<Record<string, SessionView[]>>({})
const live = ref<Record<string, Live>>({})

async function loadBilling() {
  const res = await Promise.allSettled(guests.value.map((g) => viewAsSettlements(g.id)))
  const next: Record<string, Settlements> = {}
  res.forEach((r, i) => {
    if (r.status === 'fulfilled' && r.value) next[guests.value[i].id] = { ...r.value, settlements: r.value.settlements ?? [] }
  })
  billing.value = next
}
async function loadSessions() {
  const res = await Promise.allSettled(guests.value.map((g) => viewAsSessions(g.id)))
  const next: Record<string, SessionView[]> = {}
  res.forEach((r, i) => {
    if (r.status === 'fulfilled') next[guests.value[i].id] = r.value ?? []
  })
  sessions.value = next
}
const hasLive = (g: Guest) => g.dataSource === 'ocpp' || (g.rfidTags?.length ?? 0) > 0 || !!g.vehicleName
async function loadLive() {
  const list = guests.value.filter(hasLive)
  const res = await Promise.allSettled(list.map((g) => viewAsLive(g.id)))
  const next: Record<string, Live> = {}
  res.forEach((r, i) => {
    if (r.status === 'fulfilled' && r.value) next[list[i].id] = r.value
  })
  live.value = next
}

async function loadGuests() {
  error.value = ''
  try {
    guests.value = await listGuests()
    authenticated.value = true
  } catch {
    authenticated.value = false
  } finally {
    checking.value = false
  }
}
async function reloadAll() {
  await loadGuests()
  if (!authenticated.value) return
  await Promise.all([loadBilling(), loadSessions(), loadLive()])
}
// Payments or sessions changed somewhere: refresh the numbers.
async function onChanged() {
  try {
    guests.value = await listGuests()
  } catch {
    /* keep the list */
  }
  await Promise.all([loadBilling(), loadSessions()])
}

// --- Übersicht ---
const reported = computed(() => guests.value.filter((g) => g.paymentReport && !g.paymentReport.rejectedAt))
const answering = ref('')
async function answerReport(g: Guest, received: boolean) {
  answering.value = g.id
  try {
    if (received) await createSettlement(g.id, new Date().toISOString(), g.paymentReport!.amountEUR)
    else await rejectPaymentReport(g.id)
    await onChanged()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Das hat nicht geklappt'
  } finally {
    answering.value = ''
  }
}
const allDone = computed(() => reported.value.length === 0 && unassigned.value === 0 && !backupStale.value)

const waitingText: Record<string, string> = {
  pv: 'wartet auf Sonnenstrom',
  cheap: 'wartet auf günstigen Strom',
  plan: 'wartet auf den Ladeplan',
  car: 'Auto nimmt gerade keinen Strom',
}
const wallbox = computed(() => {
  const lines: { name: string; text: string; color: string }[] = []
  for (const g of guests.value) {
    const l = live.value[g.id]
    if (!l) continue
    if (l.charging && !l.waiting) lines.push({ name: g.name, text: `lädt · ${l.powerKW.toLocaleString('de-DE', { maximumFractionDigits: 1 })} kW`, color: 'bg-emerald-500' })
    else if (l.waiting || l.charging)
      lines.push({
        name: g.name,
        text: `angemeldet · ${l.nightStart ? `wartet auf Nachtstrom ab ${l.nightStart} Uhr` : (waitingText[l.reason ?? ''] ?? 'wartet auf Ladebeginn')}`,
        color: 'bg-sky-500',
      })
  }
  return lines
})

const now = new Date()
const monthName = new Intl.DateTimeFormat('de-DE', { month: 'long' }).format(now)
const kpis = computed(() => {
  const month = rangeFor('month', new Date())
  let kWh = 0
  for (const list of Object.values(sessions.value)) kWh += filterSessions(list, month).reduce((a, s) => a + s.chargedKWh, 0)
  let open = 0
  let received = 0
  for (const b of Object.values(billing.value)) {
    open += Math.max(0, b.open.amountEUR)
    for (const s of b.settlements) {
      const t = new Date(s.at)
      if (t >= month.from && t < month.to) received += s.paidEUR ?? s.dueEUR ?? s.amountEUR
    }
  }
  return { kWh, open, received }
})

// --- Gäste ---
const dayMonth = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit' })
const COLORS = [
  'bg-indigo-100 text-indigo-800 dark:bg-indigo-900/60 dark:text-indigo-200',
  'bg-pink-100 text-pink-800 dark:bg-pink-900/60 dark:text-pink-200',
  'bg-amber-100 text-amber-800 dark:bg-amber-900/60 dark:text-amber-200',
  'bg-sky-100 text-sky-800 dark:bg-sky-900/60 dark:text-sky-200',
  'bg-violet-100 text-violet-800 dark:bg-violet-900/60 dark:text-violet-200',
]
const colorOf = (i: number) => COLORS[i % COLORS.length]
function subline(g: Guest): string {
  const l = live.value[g.id]
  if (l?.charging && !l.waiting) return `lädt gerade · ${l.powerKW.toLocaleString('de-DE', { maximumFractionDigits: 1 })} kW`
  if (l?.waiting) return 'angemeldet · wartet'
  const what = g.dataSource === 'ocpp' ? `Karte ${(g.rfidTags ?? []).join(', ') || '–'}` : g.vehicleName
  const list = sessions.value[g.id] ?? []
  const last = list.reduce((m, s) => Math.max(m, new Date(s.created).getTime()), 0)
  return last ? `${what} · zuletzt ${dayMonth.format(new Date(last))}` : what
}
function state(g: Guest): { amount: string; label: string; cls: string } {
  const b = billing.value[g.id]
  if (!b) return { amount: '', label: '', cls: '' }
  const a = b.open.amountEUR
  if (g.paymentReport && !g.paymentReport.rejectedAt) return { amount: formatEUR(a), label: 'gemeldet', cls: 'text-indigo-600 dark:text-indigo-400' }
  if (a >= 0.005) return { amount: formatEUR(a), label: 'offen', cls: 'text-amber-700 dark:text-amber-400' }
  if (a <= -0.005) return { amount: formatEUR(-a), label: 'Guthaben', cls: 'text-emerald-700 dark:text-emerald-400' }
  return { amount: '✓', label: 'bezahlt', cls: 'text-emerald-700 dark:text-emerald-400' }
}
const dot = (g: Guest) => {
  const l = live.value[g.id]
  if (l?.charging && !l.waiting) return 'bg-emerald-500'
  if (l?.waiting) return 'bg-sky-500'
  return ''
}
const currentGuest = computed(() => guests.value.find((g) => g.id === guestId.value))

function guestName(id: string): string {
  return guests.value.find((f) => f.id === id)?.name ?? 'neuen Gast'
}
function clearNotice() {
  notice.value = ''
  noticeLink.value = ''
}
function onCreated(guest: CreatedGuest) {
  lastCreated.value = guest
  createOpen.value = false
  clearNotice()
  void reloadAll()
}
// The guest's id is the link slug: a new link changes it, back to the list.
function onRegenerated(link: string) {
  lastCreated.value = null
  notice.value = 'Neuer Link:'
  noticeLink.value = link
  go('gaeste')
  void reloadAll()
}
function onDeleted(guest: Guest) {
  guests.value = guests.value.filter((f) => f.id !== guest.id)
  if (lastCreated.value?.id === guest.id) lastCreated.value = null
  notice.value = `${guest.name} wurde gelöscht.`
  noticeLink.value = ''
  go('gaeste')
}
function onUpdated(updated: Guest) {
  const i = guests.value.findIndex((f) => f.id === updated.id)
  if (i !== -1) guests.value[i] = updated
}

function onLoginSuccess() {
  authenticated.value = true
  void start()
}
async function logout() {
  try {
    await adminLogout()
  } finally {
    authenticated.value = false
    guests.value = []
    lastCreated.value = null
    clearNotice()
  }
}

let timer: ReturnType<typeof setInterval> | undefined
async function start() {
  await reloadAll()
  if (!authenticated.value) return
  clearInterval(timer)
  timer = setInterval(async () => {
    try {
      guests.value = await listGuests()
    } catch {
      return
    }
    void loadLive()
    void loadBilling()
  }, 30_000)
}
onMounted(() => {
  window.addEventListener('hashchange', onHash)
  void start()
})
onUnmounted(() => {
  clearInterval(timer)
  window.removeEventListener('hashchange', onHash)
})
</script>

<template>
  <main>
    <div v-if="checking" class="flex min-h-dvh items-center justify-center text-sm text-gray-400">Lade...</div>
    <AdminLogin v-else-if="!authenticated" @success="onLoginSuccess" />
    <div v-else class="mx-auto max-w-6xl px-4 pt-4 pb-28 lg:flex lg:gap-8 lg:pt-8 lg:pb-10">
      <!-- side bar (desktop) -->
      <aside class="hidden w-52 shrink-0 lg:block">
        <div class="sticky top-8 space-y-6">
          <BrandHeader subtitle="Admin" />
          <nav class="space-y-1" aria-label="Bereiche">
            <button
              v-for="s in SECTIONS"
              :key="s.id"
              type="button"
              class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm font-bold"
              :class="section === s.id ? 'bg-white text-indigo-700 shadow-sm dark:bg-gray-900 dark:text-indigo-300' : 'text-gray-500 hover:bg-white/60 dark:text-gray-400 dark:hover:bg-gray-900/60'"
              @click="go(s.id)"
            >
              <span aria-hidden="true">{{ s.icon }}</span>{{ s.label }}
              <span v-if="s.id === 'uebersicht' && !allDone" class="ml-auto size-2 rounded-full bg-amber-500" aria-label="Zu erledigen"></span>
            </button>
          </nav>
          <button v-if="!inPanel" type="button" class="btn-outline w-full" @click="logout">Abmelden</button>
        </div>
      </aside>

      <div class="min-w-0 flex-1 lg:max-w-3xl">
        <div class="mb-4 flex items-center justify-between gap-4 lg:hidden">
          <BrandHeader subtitle="Admin" />
          <button v-if="!inPanel" type="button" class="btn-outline" @click="logout">Abmelden</button>
        </div>

        <div v-if="lastCreated" class="alert-success mb-4 space-y-3">
          <p class="font-medium">Zugang für {{ guestName(lastCreated.id) }} - die PIN wird nur jetzt angezeigt.</p>
          <div class="flex flex-wrap items-center gap-3">
            <a :href="lastCreated.link" target="_blank" rel="noopener" class="break-all underline">{{ lastCreated.link }}</a>
            <CopyButton :text="lastCreated.link" label="Link kopieren" />
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <span>PIN:</span>
            <span class="font-mono text-xl font-semibold tracking-widest select-all">{{ lastCreated.pin }}</span>
            <CopyButton :text="lastCreated.pin" label="PIN kopieren" />
          </div>
        </div>
        <div v-if="notice" class="alert-success mb-4 flex flex-wrap items-center gap-3">
          <span>{{ notice }}</span>
          <template v-if="noticeLink">
            <span class="break-all select-all">{{ noticeLink }}</span>
            <CopyButton :text="noticeLink" label="Link kopieren" />
          </template>
          <button type="button" class="ml-auto font-bold" aria-label="Hinweis schließen" @click="clearNotice">✕</button>
        </div>

        <!-- ÜBERSICHT -->
        <section v-show="section === 'uebersicht'" class="space-y-4" data-testid="sec-uebersicht">
          <h1 class="text-2xl font-extrabold">Übersicht</h1>
          <div class="box !py-3.5" data-testid="wallbox-now">
            <p v-if="!wallbox.length" class="flex items-center gap-3 text-sm text-gray-500 dark:text-gray-400">
              <span class="size-2.5 rounded-full bg-gray-300 dark:bg-gray-600"></span>Gerade lädt niemand
            </p>
            <p v-for="w in wallbox" :key="w.name" class="flex items-center gap-3 py-0.5 text-sm">
              <span class="size-2.5 shrink-0 rounded-full" :class="w.color"></span><span><b>{{ w.name }}</b> {{ w.text }}</span>
            </p>
          </div>

          <div class="box" data-testid="todos">
            <p class="label-caps mb-1">Zu erledigen</p>
            <p v-if="allDone" class="py-2 text-sm font-bold text-emerald-700 dark:text-emerald-400" data-testid="all-done">✓ Alles erledigt</p>
            <ul class="divide-y divide-gray-100 dark:divide-gray-800">
              <li v-for="g in reported" :key="'report-' + g.id" class="py-3" data-testid="report-notice">
                <p class="text-sm font-bold">💶 {{ g.name }} hat {{ formatEUR(g.paymentReport!.amountEUR) }} als überwiesen gemeldet</p>
                <p class="text-xs text-gray-500 dark:text-gray-400">
                  am {{ dayMonth.format(new Date(g.paymentReport!.reportedAt)) }} · bitte Kontoeingang prüfen
                </p>
                <div class="mt-2 flex flex-wrap gap-2">
                  <button type="button" class="btn-primary" :disabled="answering === g.id" @click="answerReport(g, true)">✓ Eingang bestätigen</button>
                  <button type="button" class="btn-outline" :disabled="answering === g.id" @click="answerReport(g, false)">Nicht erhalten</button>
                </div>
              </li>
              <li v-if="backupStale" class="py-3" data-testid="backup-warning">
                <p class="text-sm font-bold">💾 Seit über 2 Tagen keine Sicherung</p>
                <button type="button" class="mt-2 btn-outline" @click="go('einstellungen')">Zu den Sicherungen</button>
              </li>
            </ul>
          </div>
          <AdminUnassigned :guests="guests" @assigned="onChanged" @count="unassigned = $event" />
          <UpdateNotice />

          <div class="grid grid-cols-3 gap-3" data-testid="kpis">
            <div class="box !p-3 sm:!p-4">
              <p class="text-lg font-extrabold text-amber-700 tabular-nums sm:text-xl dark:text-amber-400">{{ formatEUR(kpis.open) }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">offen gesamt</p>
            </div>
            <div class="box !p-3 sm:!p-4">
              <p class="text-lg font-extrabold tabular-nums sm:text-xl">{{ Math.round(kpis.kWh).toLocaleString('de-DE') }} kWh</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">geladen im {{ monthName }}</p>
            </div>
            <div class="box !p-3 sm:!p-4">
              <p class="text-lg font-extrabold tabular-nums sm:text-xl">{{ formatEUR(kpis.received) }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">eingegangen im {{ monthName }}</p>
            </div>
          </div>
        </section>

        <!-- GÄSTE -->
        <section v-if="section === 'gaeste' && !guestId" class="space-y-4" data-testid="sec-gaeste">
          <div class="flex items-center justify-between gap-4">
            <h1 class="text-2xl font-extrabold">Gäste</h1>
            <button v-if="!createOpen" type="button" class="btn-primary" @click="createOpen = true">+ Neuer Gast</button>
          </div>
          <div v-if="createOpen" class="box">
            <h2 class="heading mb-4">Neuen Gast anlegen</h2>
            <AdminGuestForm @created="onCreated" @cancel="createOpen = false" />
          </div>
          <div class="box !py-1">
            <p v-if="guests.length === 0" class="py-6 text-center text-gray-400">Noch keine Gäste angelegt.</p>
            <ul class="divide-y divide-gray-100 dark:divide-gray-800">
              <li v-for="(g, i) in guests" :key="g.id">
                <button type="button" class="flex w-full items-center gap-3 py-3 text-left" data-testid="guest-row" @click="go(`gast/${g.id}`)">
                  <span class="relative grid size-10 shrink-0 place-items-center rounded-full font-extrabold" :class="colorOf(i)">
                    {{ g.name.trim().charAt(0).toUpperCase() }}
                    <span v-if="dot(g)" data-testid="charging-dot" class="absolute -right-0.5 -bottom-0.5 size-3 rounded-full border-2 border-white dark:border-gray-900" :class="dot(g)"></span>
                  </span>
                  <span class="min-w-0 flex-1">
                    <span class="block truncate font-bold">{{ g.name }}</span>
                    <span class="block truncate text-xs text-gray-500 dark:text-gray-400">{{ subline(g) }}</span>
                  </span>
                  <span class="text-right">
                    <span class="block font-extrabold tabular-nums" :class="state(g).label === 'bezahlt' || state(g).label === 'Guthaben' ? state(g).cls : ''">{{ state(g).amount }}</span>
                    <span class="block text-[11px] font-bold" :class="state(g).cls" data-testid="guest-state">{{ state(g).label }}</span>
                  </span>
                  <span class="text-gray-300 dark:text-gray-600" aria-hidden="true">›</span>
                </button>
              </li>
            </ul>
          </div>
          <p class="text-center text-xs text-gray-400">
            <span class="mr-1 inline-block size-2 rounded-full bg-emerald-500"></span>lädt
            <span class="mr-1 ml-3 inline-block size-2 rounded-full bg-sky-500"></span>angemeldet, wartet
          </p>
        </section>

        <AdminGuestPage
          v-if="section === 'gaeste' && currentGuest"
          :key="currentGuest.id"
          :guest="currentGuest"
          @back="go('gaeste')"
          @updated="onUpdated"
          @regenerated="onRegenerated"
          @deleted="onDeleted"
          @changed="onChanged"
        />
        <p v-else-if="section === 'gaeste' && guestId" class="box text-sm text-gray-500">
          Gast nicht gefunden. <button type="button" class="font-bold underline" @click="go('gaeste')">Zur Liste</button>
        </p>

        <!-- ZAHLUNGEN -->
        <AdminPayments
          v-if="section === 'zahlungen'"
          :rows="guests.map((g) => ({ guest: g, billing: billing[g.id] }))"
          @open="go(`gast/${$event}`)"
          @changed="onChanged"
        />

        <!-- EINSTELLUNGEN (stays mounted: the backup check feeds the to-dos) -->
        <section v-show="section === 'einstellungen'" class="space-y-3 [&>*]:!mt-3 [&_h2.heading]:!text-base [&_h2.heading]:!normal-case" data-testid="settings-tab">
          <h1 class="text-2xl font-extrabold">Einstellungen</h1>
          <AdminOCPP />
          <AdminSettings />
          <AdminBackups @stale="backupStale = $event" />
          <details class="box group" data-testid="system">
            <summary class="flex cursor-pointer list-none items-center justify-between gap-4 [&::-webkit-details-marker]:hidden">
              <h2 class="heading">System</h2>
              <span class="flex items-center gap-3 text-sm text-gray-500 dark:text-gray-400">
                Version {{ runtime().version || 'dev' }}
                <span aria-hidden="true" class="transition-transform group-open:rotate-180">▾</span>
              </span>
            </summary>
            <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">
              Updates kommen über Home Assistant → Einstellungen → Apps → Ladegast. Was sich geändert hat, steht dort im
              Reiter „Änderungen“ und auf
              <a href="https://github.com/chza26/ladegast-ha/blob/main/ladegast/CHANGELOG.md" target="_blank" rel="noopener" class="underline">GitHub</a>.
            </p>
          </details>
        </section>

        <p v-if="error" role="alert" class="mt-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
          {{ error }}
        </p>
      </div>

      <!-- tab bar (phone, tablet) -->
      <nav
        class="fixed inset-x-0 bottom-0 z-40 border-t border-gray-200 bg-white/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden dark:border-gray-800 dark:bg-gray-950/95"
        aria-label="Bereiche"
      >
        <div class="mx-auto flex max-w-lg">
          <button
            v-for="s in SECTIONS"
            :key="s.id"
            type="button"
            :data-testid="`nav-${s.id}`"
            :aria-current="section === s.id ? 'page' : undefined"
            class="relative flex flex-1 flex-col items-center gap-0.5 pt-2 pb-2.5 text-[11px] font-bold"
            :class="section === s.id ? 'text-indigo-600 dark:text-indigo-400' : 'text-gray-400'"
            @click="go(s.id)"
          >
            <span class="text-xl leading-none" :class="section === s.id ? '' : 'opacity-50 grayscale'" aria-hidden="true">{{ s.icon }}</span>
            {{ s.label }}
            <span v-if="s.id === 'uebersicht' && !allDone" class="absolute top-1.5 left-1/2 ml-2.5 size-2 rounded-full bg-amber-500"></span>
          </button>
        </div>
      </nav>
    </div>
  </main>
</template>
