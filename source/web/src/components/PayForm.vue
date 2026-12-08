<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { formatEUR } from '../lib/format'

// Enter what the guest actually transferred. Any difference to the amount
// due is carried over: underpaid stays open, overpaid becomes credit.
const props = defineProps<{ dueEUR: number; busy?: boolean }>()
const emit = defineEmits<{ confirm: [paidEUR: number]; cancel: [] }>()

const amount = ref(Math.max(0, Math.round(props.dueEUR * 100) / 100).toFixed(2))
const input = ref<HTMLInputElement | null>(null)

const paid = computed(() => {
  const v = Number(String(amount.value).replace(',', '.'))
  return Number.isFinite(v) && v >= 0 ? Math.round(v * 100) / 100 : NaN
})
const diff = computed(() => Math.round((props.dueEUR - paid.value) * 100) / 100)

onMounted(() => input.value?.select())
</script>

<template>
  <form class="space-y-2" data-testid="pay-form" @submit.prevent="!Number.isNaN(paid) && emit('confirm', paid)" @click.stop>
    <label class="field-label" for="pay-amount">Überwiesen (€)</label>
    <div class="flex flex-wrap items-center gap-2">
      <input
        id="pay-amount"
        ref="input"
        v-model="amount"
        inputmode="decimal"
        aria-label="Überwiesener Betrag"
        class="field !w-28 text-right tabular-nums"
      />
      <button type="submit" class="btn-primary" :disabled="busy || Number.isNaN(paid)">✓ Bestätigen</button>
      <button type="button" class="btn-outline" @click="emit('cancel')">Abbrechen</button>
    </div>
    <p class="text-xs" data-testid="pay-diff">
      <span v-if="Number.isNaN(paid)" class="text-red-600 dark:text-red-400">Bitte einen Betrag eingeben.</span>
      <span v-else-if="Math.abs(diff) < 0.005" class="text-gray-500 dark:text-gray-400">Passt genau.</span>
      <span v-else-if="diff > 0" class="text-amber-700 dark:text-amber-400">{{ formatEUR(diff) }} bleiben offen und kommen in die nächste Abrechnung.</span>
      <span v-else class="text-emerald-700 dark:text-emerald-400">{{ formatEUR(-diff) }} werden als Guthaben verrechnet.</span>
    </p>
  </form>
</template>
