<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getDashboard, getLive, getSessions, getSettlements, guestLogout, reportPayment, withdrawPaymentReport } from '../lib/api'
import type { Dashboard } from '../lib/types'
import GuestApp from './GuestApp.vue'
// Charge mode switching (Schnell laden / Smart laden) is disabled for now.

const props = defineProps<{ uuid: string }>()
const emit = defineEmits<{ loggedOut: [] }>()

const dashboard = ref<Dashboard | null>(null)
const error = ref('')
const loading = ref(true)

async function load(silent = false) {
  loading.value = !silent
  error.value = ''
  try {
    dashboard.value = await getDashboard(props.uuid)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Laden fehlgeschlagen'
  } finally {
    loading.value = false
  }
}

async function logout() {
  await guestLogout(props.uuid)
  emit('loggedOut')
}

const initials = (name: string) => name.trim().charAt(0).toUpperCase()

onMounted(load)

defineExpose({ load })
</script>

<template>
  <p v-if="loading" class="py-10 text-center text-sm text-gray-400">Lade...</p>
  <div v-else-if="error" class="mx-auto max-w-lg px-4 py-6">
    <p role="alert" class="alert-error">{{ error }}</p>
  </div>
  <GuestApp
    v-else-if="dashboard"
    :guest="dashboard.guest"
    :cache-key="`guest:${props.uuid}`"
    :load-sessions="() => getSessions(props.uuid)"
    :load-settlements="() => getSettlements(props.uuid)"
    :load-live="dashboard.guest.live || dashboard.guest.dataSource === 'ocpp' || dashboard.guest.hasCard ? () => getLive(props.uuid) : undefined"
    :payment="{ report: () => reportPayment(props.uuid), withdraw: () => withdrawPaymentReport(props.uuid) }"
    :logout="logout"
  >
    <template #header>
      <div class="mb-4 flex items-center justify-between gap-3 px-1">
        <div class="flex items-center gap-3">
          <svg class="h-9 w-9 shrink-0 text-indigo-600 dark:text-indigo-400" viewBox="0 0 32 32" fill="none" aria-hidden="true">
            <rect width="32" height="32" rx="9" fill="currentColor" />
            <path d="M17.5 5 9 18h6l-1.5 9L23 13h-6.2z" fill="#fff" />
          </svg>
          <div class="leading-tight">
            <p class="text-lg font-extrabold">Hallo {{ dashboard.guest.name }}</p>
            <p class="text-[11px] font-bold tracking-wide text-gray-400 uppercase">Ladegast</p>
          </div>
        </div>
        <span class="grid size-9 place-items-center rounded-full bg-gray-200 text-sm font-extrabold text-gray-700 dark:bg-gray-800 dark:text-gray-200" aria-hidden="true">
          {{ initials(dashboard.guest.name) }}
        </span>
      </div>
    </template>
  </GuestApp>
</template>
