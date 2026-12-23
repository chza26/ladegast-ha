<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { viewAsDashboard, viewAsLive, viewAsSessions, viewAsSettlements } from '../lib/api'
import type { Dashboard } from '../lib/types'
import GuestApp from '../components/GuestApp.vue'

const props = defineProps<{ id: string }>()

const dashboard = ref<Dashboard | null>(null)
const error = ref('')
const loading = ref(true)

async function load() {
  loading.value = true
  error.value = ''
  try {
    dashboard.value = await viewAsDashboard(props.id)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Laden fehlgeschlagen'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <main>
    <p v-if="loading" class="py-10 text-center text-sm text-gray-400">Lade...</p>
    <div v-else-if="error" class="mx-auto max-w-lg px-4 py-6">
      <p role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">{{ error }}</p>
      <RouterLink to="/admin" class="btn-outline mt-4 inline-block">← Zurück</RouterLink>
    </div>
    <GuestApp
      v-else-if="dashboard"
      :guest="dashboard.guest"
      :cache-key="`admin:${props.id}`"
      :load-sessions="() => viewAsSessions(props.id)"
      :load-settlements="() => viewAsSettlements(props.id)"
      :load-live="dashboard.guest.live || dashboard.guest.dataSource === 'ocpp' || dashboard.guest.hasCard ? () => viewAsLive(props.id) : undefined"
    >
      <template #header>
        <div class="mb-4 flex items-center justify-between gap-3 rounded-2xl bg-amber-50 px-4 py-2.5 text-sm dark:bg-amber-950/40">
          <span>👁 <b>Ansicht als {{ dashboard.guest.name }}</b></span>
          <RouterLink :to="`/admin#gast/${props.id}`" class="font-bold text-indigo-600 dark:text-indigo-400">← Zurück</RouterLink>
        </div>
      </template>
    </GuestApp>
  </main>
</template>
