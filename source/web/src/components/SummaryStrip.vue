<script setup lang="ts">
import type { Summary } from '../lib/types'
import { formatEUR, formatKWhValue, solarSharePercent } from '../lib/format'

// Today / week / month / year in one slim row instead of four boxes.
defineProps<{ items: { title: string; summary: Summary }[] }>()
</script>

<template>
  <section data-testid="summary-strip" class="box grid grid-cols-4 divide-x divide-gray-100 !px-0 !py-3 dark:divide-gray-800">
    <div v-for="it in items" :key="it.title" class="min-w-0 px-2 text-center sm:px-4" :title="`davon ${solarSharePercent(it.summary.solarKWh, it.summary.chargedKWh)} % Sonne`">
      <p class="truncate text-[10px] font-bold tracking-wide text-gray-500 uppercase sm:text-xs dark:text-gray-400">{{ it.title }}</p>
      <p class="mt-0.5 text-sm font-bold tabular-nums sm:text-base">
        {{ formatKWhValue(it.summary.chargedKWh) }}<span class="ml-0.5 text-[10px] font-normal text-gray-500 sm:text-xs dark:text-gray-400">kWh</span>
      </p>
      <p class="text-xs text-gray-600 tabular-nums sm:text-sm dark:text-gray-300">{{ formatEUR(it.summary.costEUR) }}</p>
    </div>
  </section>
</template>
