<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { adminLogout, createSettlement, getOCPPStatus, listGuests, rejectPaymentReport } from '../lib/api'
import { formatEUR } from '../lib/format'
import type { CreatedGuest, Guest } from '../lib/types'
import AdminLogin from '../components/AdminLogin.vue'
import AdminGuestForm from '../components/AdminGuestForm.vue'
import AdminSettings from '../components/AdminSettings.vue'
import AdminOCPP from '../components/AdminOCPP.vue'
import AdminBackups from '../components/AdminBackups.vue'
import AdminUnassigned from '../components/AdminUnassigned.vue'
import AdminGuestCard from '../components/AdminGuestCard.vue'
import UpdateNotice from '../components/UpdateNotice.vue'
import CopyButton from '../components/CopyButton.vue'
import BrandHeader from '../components/BrandHeader.vue'
import { runtime } from '../lib/runtime'

// In Home Assistant's sidebar panel HA handles sign-in; no logout there.
const inPanel = runtime().ingress

const checking = ref(true)
const authenticated = ref(false)
const guests = ref<Guest[]>([])
const error = ref('')
const lastCreated = ref<CreatedGuest | null>(null)
const createOpen = ref(false)
const notice = ref('')
const noticeLink = ref('')
const tab = ref<'guests' | 'settings'>('guests')
const backupStale = ref(false)

// Guests who reported "Ich habe überwiesen" and wait for confirmation.
const reported = computed(() => guests.value.filter((g) => g.paymentReport && !g.paymentReport.rejectedAt))
const answering = ref('')
async function answerReport(g: Guest, received: boolean) {
  answering.value = g.id
  try {
    if (received) await createSettlement(g.id, new Date().toISOString(), g.paymentReport!.amountEUR)
    else await rejectPaymentReport(g.id)
    await loadGuests()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Das hat nicht geklappt'
  } finally {
    answering.value = ''
  }
}

// Picks up new payment reports without a page reload.
async function refreshGuests() {
  try {
    guests.value = await listGuests()
  } catch {
    /* keep the list */
  }
}

// Names of guests currently charging at the wallbox (OCPP), for the live dot.
const chargingNames = ref(new Set<string>())
let statusTimer: ReturnType<typeof setInterval> | undefined
async function loadCharging() {
  try {
    const st = await getOCPPStatus()
    chargingNames.value = new Set((st?.active ?? []).map((a) => a.guestName).filter(Boolean))
  } catch {
    chargingNames.value = new Set()
  }
}

function guestName(id: string): string {
  return guests.value.find((f) => f.id === id)?.name ?? 'neuen Gast'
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

function onLoginSuccess() {
  authenticated.value = true
  loadGuests()
}

function clearNotice() {
  notice.value = ''
  noticeLink.value = ''
}

function onCreated(guest: CreatedGuest) {
  lastCreated.value = guest
  createOpen.value = false
  clearNotice()
  loadGuests()
}

// The guest's id is the link slug, so a regenerated link changes the id the
// row was keyed on - reload the list to pick up the new one.
function onRegenerated(link: string) {
  lastCreated.value = null
  notice.value = 'Neuer Link:'
  noticeLink.value = link
  loadGuests()
}

function onDeleted(guest: Guest) {
  guests.value = guests.value.filter((f) => f.id !== guest.id)
  if (lastCreated.value?.id === guest.id) lastCreated.value = null
  notice.value = `${guest.name} wurde gelöscht.`
  noticeLink.value = ''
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

function onUpdated(updated: Guest) {
  const i = guests.value.findIndex((f) => f.id === updated.id)
  if (i !== -1) guests.value[i] = updated
}

onMounted(async () => {
  await loadGuests()
  if (authenticated.value) {
    void loadCharging()
    statusTimer = setInterval(() => {
      void loadCharging()
      void refreshGuests()
    }, 30_000)
  }
})
onUnmounted(() => clearInterval(statusTimer))
</script>

<template>
  <main>
    <div v-if="checking" class="flex min-h-dvh items-center justify-center text-sm text-gray-400">Lade...</div>
    <AdminLogin v-else-if="!authenticated" @success="onLoginSuccess" />
    <div v-else class="mx-auto max-w-5xl px-4 py-6 sm:py-10">
      <div class="mb-6 flex items-center justify-between gap-4">
        <BrandHeader subtitle="Admin" />
        <button
          v-if="!inPanel"
          type="button"
          class="btn-outline"
          @click="logout"
        >
          Abmelden
        </button>
      </div>
      <div v-if="lastCreated" class="alert-success mb-6 space-y-3">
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
      <div v-if="notice" class="alert-success mb-6 flex flex-wrap items-center gap-3">
        <span>{{ notice }}</span>
        <template v-if="noticeLink">
          <span class="break-all select-all">{{ noticeLink }}</span>
          <CopyButton :text="noticeLink" label="Link kopieren" />
        </template>
      </div>
      <UpdateNotice />
      <div
        v-for="g in reported"
        :key="'report-' + g.id"
        class="mb-4 rounded-[10px] border border-indigo-200 bg-indigo-50 p-3 text-sm text-indigo-900 dark:border-indigo-800 dark:bg-indigo-950/50 dark:text-indigo-100"
        role="status"
        data-testid="report-notice"
      >
        <p>
          <b>💶 {{ g.name }} hat {{ formatEUR(g.paymentReport!.amountEUR) }} als überwiesen gemeldet</b>
          <span class="text-indigo-700 dark:text-indigo-300">
            · {{ new Date(g.paymentReport!.reportedAt).toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit' }) }} · Bitte Kontoeingang prüfen.</span
          >
        </p>
        <div class="mt-2 flex flex-wrap gap-2">
          <button type="button" class="btn-primary" :disabled="answering === g.id" @click="answerReport(g, true)">✓ Eingang bestätigen</button>
          <button type="button" class="btn-outline" :disabled="answering === g.id" @click="answerReport(g, false)">Nicht erhalten</button>
        </div>
      </div>
      <p
        v-if="backupStale && tab === 'guests'"
        role="alert"
        class="mb-4 rounded-[10px] border border-amber-300 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200"
        data-testid="backup-warning"
      >
        ⚠ Seit über 2 Tagen keine Sicherung.
        <button type="button" class="font-bold underline" @click="tab = 'settings'">Zu den Sicherungen</button>
      </p>
      <nav class="mb-6 flex gap-1 rounded-xl bg-gray-100 p-1 dark:bg-gray-900" role="tablist">
        <button
          v-for="t in [{ id: 'guests', label: 'Gäste' }, { id: 'settings', label: '⚙ Einstellungen' }] as const"
          :key="t.id"
          type="button"
          role="tab"
          :aria-selected="tab === t.id"
          class="flex-1 rounded-lg px-3 py-2 text-sm font-bold transition-colors"
          :class="tab === t.id ? 'bg-white shadow-sm dark:bg-gray-800' : 'text-gray-500 hover:text-gray-800 dark:text-gray-400 dark:hover:text-gray-200'"
          @click="tab = t.id"
        >
          {{ t.label }}
        </button>
      </nav>
      <template v-if="tab === 'guests'">
        <div v-if="createOpen" class="box mb-6">
          <h2 class="heading mb-4">Neuen Gast anlegen</h2>
          <AdminGuestForm @created="onCreated" @cancel="createOpen = false" />
        </div>
        <div class="box">
          <div class="mb-4 flex items-center justify-between gap-4">
            <h2 class="heading">Gäste</h2>
            <button v-if="!createOpen" type="button" class="btn-primary" @click="createOpen = true">+ Neuer Gast</button>
          </div>
          <p v-if="guests.length === 0" class="py-6 text-center text-gray-400">Noch keine Gäste angelegt.</p>
          <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <AdminGuestCard
              v-for="f in guests"
              :key="f.id"
              :guest="f"
              :charging="chargingNames.has(f.name)"
              @updated="onUpdated"
              @regenerated="onRegenerated"
              @deleted="onDeleted"
              @changed="refreshGuests"
            />
          </div>
        </div>
        <AdminUnassigned :guests="guests" @assigned="loadGuests" />
      </template>
      <div v-show="tab === 'settings'" data-testid="settings-tab">
        <AdminOCPP class="!mt-0" />
        <AdminSettings />
        <AdminBackups @stale="backupStale = $event" />
      </div>
      <p v-if="error" role="alert" class="mt-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
        {{ error }}
      </p>
    </div>
  </main>
</template>
