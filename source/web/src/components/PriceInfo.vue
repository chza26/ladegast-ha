<script setup lang="ts">
import { formatEUR } from '../lib/format'
import type { GuestInfo } from '../lib/types'

defineProps<{ guest: GuestInfo }>()
</script>

<template>
  <details
    data-testid="price-info"
    class="group rounded-2xl border border-gray-200 bg-white p-4 shadow-sm dark:border-gray-800 dark:bg-gray-900"
  >
    <summary class="flex cursor-pointer list-none items-center justify-between text-xs font-semibold tracking-wide text-gray-500 uppercase select-none [&::-webkit-details-marker]:hidden dark:text-gray-400">
      Deine Preise
      <span aria-hidden="true" class="transition-transform group-open:rotate-180">▾</span>
    </summary>
    <dl class="mt-2 flex flex-wrap gap-x-8 gap-y-1 text-sm">
      <div class="flex items-center gap-2">
        <dt class="flex items-center gap-1.5 text-gray-600 dark:text-gray-300">
          <span class="inline-block size-3 rounded-sm bg-amber-400"></span>Sonne
        </dt>
        <dd class="font-semibold">{{ formatEUR(guest.rateSolarPerKWh) }}<span class="text-xs font-normal text-gray-500 dark:text-gray-400"> / kWh</span></dd>
      </div>
      <div class="flex items-center gap-2">
        <dt class="flex items-center gap-1.5 text-gray-600 dark:text-gray-300">
          <span class="inline-block size-3 rounded-sm bg-slate-500 dark:bg-slate-400"></span>Netz
        </dt>
        <dd class="font-semibold">{{ formatEUR(guest.rateGridPerKWh) }}<span class="text-xs font-normal text-gray-500 dark:text-gray-400"> / kWh</span></dd>
      </div>
      <div class="flex items-center gap-2" data-testid="price-night">
        <dt class="flex items-center gap-1.5 text-gray-600 dark:text-gray-300">
          <span class="inline-block size-3 rounded-sm bg-violet-600 dark:bg-violet-400"></span>Nachtstrom
        </dt>
        <dd class="font-semibold">{{ formatEUR(guest.rateNightPerKWh ?? 0) }}<span class="text-xs font-normal text-gray-500 dark:text-gray-400"> / kWh</span></dd>
      </div>
    </dl>
    <p v-if="guest.dataSource === 'ocpp'" class="mt-2 text-xs text-gray-500 dark:text-gray-400">
      Kosten = Sonnenstrom × Sonnenpreis + Netzstrom × Netzpreis + Nachtstrom × Nachtpreis.
    </p>
    <p v-else-if="guest.priceSource !== 'evcc'" class="mt-2 text-xs text-gray-500 dark:text-gray-400">Kosten = Sonnenstrom × Sonnenpreis + Netzstrom × Netzpreis.</p>
  </details>
</template>
