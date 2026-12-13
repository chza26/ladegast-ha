<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { backupDownloadUrl, createBackup, listBackups, restoreBackup } from '../lib/api'
import type { Backups, BackupInfo } from '../lib/types'

const props = withDefaults(defineProps<{ reload?: () => void }>(), {
  reload: () => window.location.reload(),
})
const emit = defineEmits<{ stale: [value: boolean] }>()

// Backups: nightly copies, copies before updates/deletions/restores, plus
// manual ones. Restoring replaces all data without a restart.
const data = ref<Backups | null>(null)
const error = ref('')
const notice = ref('')
const busy = ref('')

async function load() {
  try {
    data.value = await listBackups()
    emit('stale', data.value.enabled && stale.value)
  } catch {
    data.value = null // older backend: hide the section
  }
}

onMounted(load)

const DAY = 24 * 60 * 60 * 1000

const last = computed(() => data.value?.items[0])
const stale = computed(() => {
  if (!data.value) return false
  if (!last.value) return true
  return new Date(data.value.now).getTime() - new Date(last.value.time).getTime() > 2 * DAY
})

function when(iso: string): string {
  const d = new Date(iso)
  const now = data.value ? new Date(data.value.now) : new Date()
  const time = d.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
  const day = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const diff = Math.round((day(now) - day(d)) / DAY)
  if (diff === 0) return `heute ${time}`
  if (diff === 1) return `gestern ${time}`
  return `${d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })} ${time}`
}

const status = computed(() => {
  if (!last.value) return 'Noch keine Sicherung'
  return `Letzte Sicherung: ${when(last.value.time)}${stale.value ? ' ⚠' : ' ✓'}`
})

function reasonLabel(reason: string): string {
  if (reason === 'auto') return 'Automatisch'
  if (reason === 'manuell') return 'Manuell'
  if (reason === 'gast-geloescht') return 'Vor dem Löschen eines Gasts'
  if (reason === 'vor-wiederherstellung') return 'Vor einer Wiederherstellung'
  if (reason.startsWith('update-')) return `Vor dem Update auf ${reason.slice(7)}`
  return reason
}

function size(bytes: number): string {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`
  return `${(bytes / 1024 / 1024).toLocaleString('de-DE', { maximumFractionDigits: 1 })} MB`
}

function counts(b: BackupInfo): string {
  if (!b.stats) return ''
  const parts = [`${b.stats.guests} ${b.stats.guests === 1 ? 'Gast' : 'Gäste'}`]
  if (b.stats.ocppSessions) parts.push(`${b.stats.ocppSessions} Wallbox-Ladungen`)
  if (b.stats.adjustments) parts.push(`${b.stats.adjustments} Änderungen`)
  return parts.join(' · ')
}

async function onCreate() {
  error.value = ''
  notice.value = ''
  busy.value = 'create'
  try {
    await createBackup()
    notice.value = 'Sicherung angelegt.'
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Sicherung fehlgeschlagen'
  } finally {
    busy.value = ''
  }
}

async function onRestore(b: BackupInfo) {
  const msg =
    `Stand vom ${when(b.time)} wiederherstellen?\n\n` +
    'Alle Gäste, Ladungen und Abrechnungen werden durch diese Sicherung ersetzt. ' +
    'Der aktuelle Stand wird vorher gesichert und kann ebenso zurückgeholt werden.'
  if (!window.confirm(msg)) return
  error.value = ''
  notice.value = ''
  busy.value = b.name
  try {
    await restoreBackup(b.name)
    notice.value = 'Wiederhergestellt. Die Seite wird neu geladen …'
    setTimeout(props.reload, 1200)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Wiederherstellen fehlgeschlagen'
    busy.value = ''
    await load()
  }
}
</script>

<template>
  <details v-if="data && data.enabled" class="box group mt-6" data-testid="backups">
    <summary class="flex cursor-pointer list-none items-center justify-between gap-4 [&::-webkit-details-marker]:hidden">
      <h2 class="heading">Sicherungen</h2>
      <span class="flex items-center gap-3 text-sm text-gray-500 dark:text-gray-400">
        <span data-testid="backup-status" :class="stale ? 'font-bold text-amber-600 dark:text-amber-400' : ''">{{ status }}</span>
        <span aria-hidden="true" class="transition-transform group-open:rotate-180">▾</span>
      </span>
    </summary>

    <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">
      Jede Nacht um 3 Uhr wird automatisch gesichert, zusätzlich vor Updates, vor dem Löschen eines Gasts und vor
      jeder Wiederherstellung. Aufbewahrt werden die letzten 7 Tage und je eine Sicherung pro Monat für ein Jahr.
      Ablage: <code class="font-mono text-xs">{{ data.dir }}</code>
    </p>

    <p v-if="stale" role="alert" class="mt-4 rounded-[10px] border border-amber-300 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200" data-testid="backup-stale">
      {{ last ? 'Die letzte Sicherung ist älter als 2 Tage.' : 'Es gibt noch keine Sicherung.' }}
      Bitte jetzt sichern und den Speicherplatz prüfen.
    </p>

    <div class="mt-4 flex flex-wrap items-center gap-3">
      <button type="button" class="btn-primary" :disabled="busy !== ''" data-testid="backup-create" @click="onCreate">
        {{ busy === 'create' ? 'Sichere …' : 'Jetzt sichern' }}
      </button>
      <span v-if="notice" class="text-sm text-emerald-700 dark:text-emerald-400" role="status">{{ notice }}</span>
    </div>
    <p v-if="error" role="alert" class="alert-error mt-4">{{ error }}</p>

    <ul v-if="data.items.length" class="mt-4 divide-y divide-gray-200 dark:divide-gray-800" data-testid="backup-list">
      <li v-for="b in data.items" :key="b.name" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 py-3">
        <div class="min-w-0">
          <p class="font-semibold">{{ when(b.time) }}</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            {{ reasonLabel(b.reason) }} · {{ size(b.size) }}<template v-if="counts(b)"> · {{ counts(b) }}</template>
          </p>
        </div>
        <div class="flex gap-2">
          <a class="btn-outline" :href="backupDownloadUrl(b.name)" :download="b.name">Herunterladen</a>
          <button type="button" class="btn-outline" :disabled="busy !== ''" @click="onRestore(b)">
            {{ busy === b.name ? 'Stelle wieder her …' : 'Wiederherstellen' }}
          </button>
        </div>
      </li>
    </ul>
  </details>
</template>
