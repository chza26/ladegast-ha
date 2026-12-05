<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { assignOCPPSession, listOCPPSessions } from '../lib/api'
import type { Guest, OCPPSession } from '../lib/types'
import { formatDateTime, formatKWhValue } from '../lib/format'

// Wallbox sessions whose RFID card belongs to no guest. Hidden when empty.
const props = defineProps<{ guests: Guest[] }>()
const emit = defineEmits<{ assigned: [] }>()

const sessions = ref<OCPPSession[]>([])
const error = ref('')

async function load() {
  try {
    sessions.value = (await listOCPPSessions(true)) ?? []
  } catch {
    sessions.value = [] // OCPP not available: nothing to show
  }
}

async function assign(s: OCPPSession, guestId: string) {
  if (!guestId) return
  error.value = ''
  try {
    await assignOCPPSession(s.id, guestId)
    sessions.value = sessions.value.filter((x) => x.id !== s.id)
    emit('assigned')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Zuordnen fehlgeschlagen'
  }
}

onMounted(load)
defineExpose({ load })
</script>

<template>
  <section v-if="sessions.length" class="box mt-6 border-amber-300 dark:border-amber-800" data-testid="unassigned">
    <h2 class="heading mb-1">⚠ Nicht zugeordnete Ladevorgänge ({{ sessions.length }})</h2>
    <p class="mb-4 text-sm text-gray-500 dark:text-gray-400">
      Geladen mit einer Karte, die keinem Gast gehört. Tipp: Trägst du die Karte bei einem Gast ein, werden seine Ladevorgänge automatisch zugeordnet.
    </p>
    <ul class="divide-y divide-gray-100 dark:divide-gray-800">
      <li v-for="s in sessions" :key="s.id" class="flex flex-wrap items-center justify-between gap-3 py-2 text-sm">
        <span>
          <span class="font-semibold">{{ formatDateTime(s.start) }}</span>
          · {{ formatKWhValue(s.kWh) }} kWh ·
          <span class="font-mono">{{ s.idTag ? `Karte ${s.idTag}` : 'ohne Karte' }}</span>
        </span>
        <select
          :aria-label="`Ladevorgang vom ${formatDateTime(s.start)} zuordnen`"
          class="field !w-56"
          @change="assign(s, ($event.target as HTMLSelectElement).value)"
        >
          <option value="">Gast wählen …</option>
          <option v-for="g in props.guests" :key="g.id" :value="g.id">{{ g.name }}</option>
        </select>
      </li>
    </ul>
    <p v-if="error" role="alert" class="alert-error mt-2">{{ error }}</p>
  </section>
</template>
