<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { newerReleases, type Release } from '../lib/updates'
import { runtime } from '../lib/runtime'

// Shows the admin that a newer Ladegast version is available, with what is
// new. Can be dismissed per version.
const props = defineProps<{ current?: string; fetchText?: () => Promise<string> }>()

const releases = ref<Release[]>([])
const DISMISS_KEY = 'ladegast.updateDismissed'

onMounted(async () => {
  try {
    const found = await newerReleases(props.current ?? runtime().version, props.fetchText)
    if (found.length && localStorage.getItem(DISMISS_KEY) !== found[0].version) releases.value = found
  } catch {
    // offline or GitHub unreachable: just no notice
  }
})

function dismiss() {
  if (releases.value.length) localStorage.setItem(DISMISS_KEY, releases.value[0].version)
  releases.value = []
}
</script>

<template>
  <section
    v-if="releases.length"
    data-testid="update-notice"
    class="mb-6 rounded-2xl border border-sky-200 bg-sky-50 p-4 text-sm dark:border-sky-900 dark:bg-sky-950/30"
  >
    <div class="flex items-start justify-between gap-3">
      <p class="font-bold text-sky-800 dark:text-sky-300">
        🔔 Version {{ releases[0].version }} ist verfügbar
        <span class="font-normal text-sky-700/80 dark:text-sky-300/80">(installiert: {{ current ?? runtime().version }})</span>
      </p>
      <button type="button" class="text-sky-700 hover:text-sky-900 dark:text-sky-300" aria-label="Hinweis ausblenden" @click="dismiss">✕</button>
    </div>
    <details class="mt-2">
      <summary class="cursor-pointer text-sky-800 select-none dark:text-sky-300">Das ist neu</summary>
      <div v-for="r in releases" :key="r.version" class="mt-2">
        <p class="font-semibold">{{ r.version }}</p>
        <ul class="ml-5 list-disc text-gray-700 dark:text-gray-300">
          <li v-for="(n, i) in r.notes" :key="i">{{ n }}</li>
        </ul>
      </div>
    </details>
    <p class="mt-2 text-xs text-gray-600 dark:text-gray-400">
      Aktualisieren: Home Assistant → Einstellungen → Apps → Ladegast → Aktualisieren.
    </p>
  </section>
</template>
