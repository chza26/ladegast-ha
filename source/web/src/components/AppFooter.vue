<script setup lang="ts">
import { runtime } from '../lib/runtime'

// Minimal footer shown on every page (admin and guest).
const repoUrl = 'https://github.com/chza26/ladegast-ha'
const version = runtime().version
</script>

<template>
  <footer class="px-4 pt-2 pb-6 text-center text-xs text-gray-400">
    <span v-if="version" data-testid="version">Version {{ version }} · </span>
    <a :href="repoUrl" target="_blank" rel="noopener noreferrer" class="hover:text-gray-600 hover:underline dark:hover:text-gray-200">
      Ladegast auf GitHub
    </a>
  </footer>
</template>
