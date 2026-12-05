<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { Guest, Settlements } from '../lib/types'
import { createSettlement, viewAsSettlements } from '../lib/api'
import { formatEUR } from '../lib/format'
import AdminGuestDialog from './AdminGuestDialog.vue'

const props = defineProps<{ guest: Guest }>()
const emit = defineEmits<{
  updated: [guest: Guest]
  regenerated: [link: string]
  deleted: [guest: Guest]
}>()

const open = ref(false)

// Open amount since the last settlement; "Bezahlt" settles everything up to now.
const billing = ref<Settlements | null>(null)
const billingError = ref(false)
const paying = ref(false)

async function loadBilling() {
  try {
    billing.value = await viewAsSettlements(props.guest.id)
    billingError.value = false
  } catch {
    billingError.value = true
  }
}

const owes = () => (billing.value?.open.amountEUR ?? 0) >= 0.005
const lastPaid = () => {
  const list = billing.value?.settlements ?? []
  return list.length ? new Date(list[list.length - 1].at) : null
}
const shortDate = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: '2-digit' })

async function markPaid() {
  if (!billing.value) return
  if (!window.confirm(`${formatEUR(billing.value.open.amountEUR)} von ${props.guest.name} als bezahlt markieren?`)) return
  paying.value = true
  try {
    await createSettlement(props.guest.id, new Date().toISOString())
    await loadBilling()
  } catch (e) {
    window.alert(e instanceof Error ? e.message : 'Abrechnung fehlgeschlagen')
  } finally {
    paying.value = false
  }
}

function closeDialog() {
  open.value = false
  void loadBilling() // settlements may have changed in the dialog
}

onMounted(loadBilling)
const rate = (v: number) => new Intl.NumberFormat('de-DE', { minimumFractionDigits: 2, maximumFractionDigits: 4 }).format(v)

// Mobile: compact card (name + vehicle on top, both prices side by side).
// md+: regular table cells.
const cell = 'px-3 md:table-cell md:py-3'
const priceCell =
  cell + ' inline-block w-1/3 text-sm before:mr-1.5 before:text-xs before:font-bold before:text-gray-400 before:uppercase before:content-[attr(data-label)] md:w-auto md:text-base md:before:content-none'
</script>

<template>
  <tr
    class="relative block cursor-pointer border-b border-gray-200 py-3 transition-colors last:border-0 hover:bg-gray-50 md:table-row md:py-0 dark:border-gray-800 dark:hover:bg-gray-950/50"
    @click="open = true"
  >
    <td :class="[cell, 'block pr-24 font-bold md:pr-3']">{{ guest.name }}</td>
    <td :class="[cell, 'block pb-1 text-sm text-gray-400 md:text-base md:text-inherit']"><template v-if="guest.dataSource === 'ocpp'"><span class="rounded bg-sky-100 px-1.5 py-0.5 text-xs font-bold text-sky-700 dark:bg-sky-900/50 dark:text-sky-300" title="Ladevorgänge von der Wallbox (OCPP)">Wallbox</span><span class="ml-2 font-mono text-xs">{{ (guest.rfidTags ?? []).join(', ') || 'keine Karte' }}</span></template><template v-else>{{ guest.vehicleName }}</template><span v-if="guest.priceSource === 'evcc' && guest.dataSource !== 'ocpp'" class="ml-2 rounded bg-indigo-100 px-1.5 py-0.5 text-xs font-bold text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-300" title="Abrechnung mit EVCC-Preis">EVCC-Preis</span></td>
    <td data-label="Sonne" :class="priceCell">{{ rate(guest.rateSolarPerKWh) }}</td>
    <td data-label="Netz" :class="priceCell">{{ rate(guest.rateGridPerKWh) }}</td>
    <td data-label="Nacht" :class="priceCell">{{ rate(guest.rateNightPerKWh ?? 0) }}</td>
    <td :class="[cell, 'block pt-2 md:pt-3']" data-testid="open-amount">
      <span v-if="billingError" class="text-gray-400" title="Offener Betrag nicht verfügbar">–</span>
      <span v-else-if="!billing" class="text-gray-400">…</span>
      <span v-else-if="owes()" class="flex flex-wrap items-center gap-2">
        <span class="font-semibold">{{ formatEUR(billing.open.amountEUR) }}</span>
        <button
          type="button"
          class="btn-outline !px-2 !py-1 text-xs"
          :disabled="paying"
          :aria-label="`${guest.name}: offenen Betrag als bezahlt markieren`"
          @click.stop="markPaid"
        >
          ✓ Bezahlt
        </button>
      </span>
      <span v-else class="text-sm text-gray-400">
        {{ lastPaid() ? `bezahlt ${shortDate.format(lastPaid()!)}` : formatEUR(0) }}
      </span>
    </td>
    <td class="absolute top-2 right-2 md:static md:table-cell md:px-3 md:py-2 md:text-right">
      <div class="flex justify-end gap-2">
        <RouterLink
          :to="`/admin/view-as/${guest.id}`"
          class="btn-outline !px-3"
          :aria-label="`Ansehen als ${guest.name}`"
          :title="`Ansehen als ${guest.name}`"
          @click.stop
        >
          <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" />
            <circle cx="12" cy="12" r="3" />
          </svg>
        </RouterLink>
        <button type="button" class="btn-outline !px-3 md:!px-4" :aria-label="`${guest.name} bearbeiten`" @click.stop="open = true">
          <span class="md:hidden" aria-hidden="true">✎</span>
          <span class="hidden md:inline">Bearbeiten</span>
        </button>
      </div>
    </td>
  </tr>
  <Teleport to="body">
    <AdminGuestDialog
      v-if="open"
      :guest="guest"
      @close="closeDialog"
      @updated="emit('updated', $event)"
      @regenerated="emit('regenerated', $event)"
      @deleted="emit('deleted', $event)"
    />
  </Teleport>
</template>
