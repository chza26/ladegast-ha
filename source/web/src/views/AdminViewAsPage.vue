<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { viewAsDashboard, viewAsLive, viewAsSessions, viewAsSettlements } from '../lib/api'
import type { Dashboard } from '../lib/types'
import SummaryCard from '../components/SummaryCard.vue'
import LiveCard from '../components/LiveCard.vue'
import PriceInfo from '../components/PriceInfo.vue'
import UsageExplorer from '../components/UsageExplorer.vue'
import BrandHeader from '../components/BrandHeader.vue'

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
  <main class="mx-auto max-w-5xl px-4 py-6 sm:py-10">
    <div class="flex items-center justify-between gap-4">
      <BrandHeader subtitle="Admin" />
      <RouterLink to="/admin" class="btn-outline">← Zurück</RouterLink>
    </div>
    <p v-if="loading" class="mt-6 text-sm text-gray-400">Lade...</p>
    <p v-else-if="error" role="alert" class="mt-6 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
      {{ error }}
    </p>
    <template v-else-if="dashboard">
      <h2 class="heading mt-6 mb-6">Ansicht als {{ dashboard.guest.name }}</h2>
      <LiveCard v-if="dashboard.guest.dataSource === 'ocpp'" :load="() => viewAsLive(props.id)" @finished="load()" />
      <div class="mb-6 grid grid-cols-2 gap-4 sm:grid-cols-4">
        <SummaryCard title="Heute" :summary="dashboard.today" />
        <SummaryCard title="Diese Woche" :summary="dashboard.thisWeek" />
        <SummaryCard title="Dieser Monat" :summary="dashboard.thisMonth" />
        <SummaryCard title="Dieses Jahr" :summary="dashboard.thisYear" />
      </div>
      <PriceInfo :guest="dashboard.guest" />
      <UsageExplorer
        :cache-key="`admin:${props.id}`"
        :load="() => viewAsSessions(props.id)"
        :load-settlements="() => viewAsSettlements(props.id)"
      />
    </template>
  </main>
</template>
