<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Guest, Settlements } from '../lib/types'
import { createSettlement, rejectPaymentReport } from '../lib/api'
import { formatEUR, formatKWhValue } from '../lib/format'
import PayForm from './PayForm.vue'

// All guests' money in one place: who owes what, and every payment so far.
const props = defineProps<{ rows: { guest: Guest; billing?: Settlements }[] }>()
const emit = defineEmits<{ open: [guestId: string]; changed: [] }>()

const date = new Intl.DateTimeFormat('de-DE', { day: '2-digit', month: '2-digit', year: '2-digit' })
const pending = (g: Guest, b?: Settlements) => {
  const r = b?.paymentReport ?? g.paymentReport
  return r && !r.rejectedAt ? r : null
}

const open = computed(() =>
  props.rows
    .filter((r) => r.billing && Math.abs(r.billing.open.amountEUR) >= 0.005)
    .sort((a, b) => b.billing!.open.amountEUR - a.billing!.open.amountEUR),
)
const openSum = computed(() => open.value.reduce((a, r) => a + Math.max(0, r.billing!.open.amountEUR), 0))

const received = computed(() =>
  props.rows
    .flatMap((r) =>
      (r.billing?.settlements ?? []).map((s) => {
        const due = s.dueEUR ?? s.amountEUR
        const paid = s.paidEUR ?? due
        return { id: s.id, guestId: r.guest.id, name: r.guest.name, at: new Date(s.at), kWh: s.chargedKWh, due, paid, diff: Math.round((paid - due) * 100) / 100 }
      }),
    )
    .sort((a, b) => b.at.getTime() - a.at.getTime()),
)
const shown = ref(15)

const payFor = ref('')
const busy = ref('')
async function pay(g: Guest, eur: number) {
  busy.value = g.id
  try {
    await createSettlement(g.id, new Date().toISOString(), eur)
    payFor.value = ''
    emit('changed')
  } catch (e) {
    window.alert(e instanceof Error ? e.message : 'Abrechnung fehlgeschlagen')
  } finally {
    busy.value = ''
  }
}
async function reject(g: Guest) {
  busy.value = g.id
  try {
    await rejectPaymentReport(g.id)
    emit('changed')
  } catch (e) {
    window.alert(e instanceof Error ? e.message : 'Das hat nicht geklappt')
  } finally {
    busy.value = ''
  }
}
</script>

<template>
  <div class="space-y-4" data-testid="payments">
    <h1 class="text-2xl font-extrabold">Zahlungen</h1>

    <section class="box">
      <div class="mb-1 flex items-baseline justify-between">
        <p class="label-caps">Offen</p>
        <p v-if="openSum > 0" class="text-sm font-bold text-amber-700 tabular-nums dark:text-amber-400">{{ formatEUR(openSum) }}</p>
      </div>
      <p v-if="!open.length" class="py-4 text-center text-sm text-emerald-700 dark:text-emerald-400" data-testid="nothing-open">✓ Alle haben bezahlt</p>
      <ul class="divide-y divide-gray-100 dark:divide-gray-800">
        <li v-for="r in open" :key="r.guest.id" class="py-3" data-testid="open-row">
          <div class="flex items-center justify-between gap-3">
            <button type="button" class="min-w-0 text-left" @click="emit('open', r.guest.id)">
              <p class="font-bold">{{ r.guest.name }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                <template v-if="pending(r.guest, r.billing)">💶 Überweisung gemeldet</template>
                <template v-else-if="r.billing!.open.amountEUR < 0">Guthaben</template>
                <template v-else>
                  {{ r.billing!.open.since ? `seit ${date.format(new Date(r.billing!.open.since))} · ` : '' }}{{ formatKWhValue(r.billing!.open.chargedKWh) }} kWh
                </template>
              </p>
            </button>
            <div class="flex shrink-0 items-center gap-2">
              <span class="font-extrabold tabular-nums" :class="r.billing!.open.amountEUR < 0 ? 'text-emerald-700 dark:text-emerald-400' : ''">
                {{ r.billing!.open.amountEUR < 0 ? '+' : '' }}{{ formatEUR(Math.abs(r.billing!.open.amountEUR)) }}
              </span>
              <template v-if="r.billing!.open.amountEUR > 0 && payFor !== r.guest.id">
                <button
                  v-if="pending(r.guest, r.billing)"
                  type="button"
                  class="btn-primary !px-3 !py-1.5 text-xs"
                  :disabled="busy === r.guest.id"
                  data-testid="pay-confirm"
                  @click="pay(r.guest, pending(r.guest, r.billing)!.amountEUR)"
                >
                  Bestätigen
                </button>
                <button v-else type="button" class="btn-outline !px-3 !py-1.5 text-xs" data-testid="pay-open" @click="payFor = r.guest.id">✓ Bezahlt</button>
              </template>
            </div>
          </div>
          <div v-if="pending(r.guest, r.billing) && payFor !== r.guest.id" class="mt-2 flex justify-end gap-2 text-xs">
            <button type="button" class="font-bold text-gray-500 underline dark:text-gray-400" @click="payFor = r.guest.id">Anderer Betrag</button>
            <button type="button" class="font-bold text-gray-500 underline dark:text-gray-400" :disabled="busy === r.guest.id" @click="reject(r.guest)">Nicht erhalten</button>
          </div>
          <PayForm
            v-if="payFor === r.guest.id"
            class="mt-2"
            :due-e-u-r="r.billing!.open.amountEUR"
            :busy="busy === r.guest.id"
            @confirm="pay(r.guest, $event)"
            @cancel="payFor = ''"
          />
        </li>
      </ul>
    </section>

    <section class="box">
      <p class="label-caps mb-1">Eingegangen</p>
      <p v-if="!received.length" class="py-4 text-center text-sm text-gray-500 dark:text-gray-400">Noch keine Zahlungen</p>
      <ul class="divide-y divide-gray-100 dark:divide-gray-800">
        <li v-for="p in received.slice(0, shown)" :key="p.id" class="flex items-center justify-between gap-3 py-3" data-testid="received-row">
          <button type="button" class="min-w-0 text-left" @click="emit('open', p.guestId)">
            <p class="text-sm font-bold">{{ date.format(p.at) }} · {{ p.name }}</p>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              {{ formatKWhValue(p.kWh) }} kWh<template v-if="Math.abs(p.diff) >= 0.005"> · {{ formatEUR(p.due) }} fällig</template>
            </p>
          </button>
          <div class="text-right">
            <p class="font-extrabold tabular-nums">{{ formatEUR(p.paid) }}</p>
            <span
              class="rounded-full px-2 py-0.5 text-[11px] font-bold"
              :class="p.diff < -0.005 ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-200' : 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-200'"
            >
              {{ p.diff < -0.005 ? `${formatEUR(-p.diff)} Rest` : p.diff > 0.005 ? `+${formatEUR(p.diff)} Guthaben` : '✓' }}
            </span>
          </div>
        </li>
      </ul>
      <button v-if="received.length > shown" type="button" class="w-full pt-3 text-sm font-bold text-indigo-600 dark:text-indigo-400" @click="shown += 30">
        Ältere anzeigen
      </button>
    </section>
  </div>
</template>
