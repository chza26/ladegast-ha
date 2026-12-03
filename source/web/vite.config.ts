/// <reference types="vitest/config" />
import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue(), tailwindcss()],
  // Relative asset URLs: the server injects <base href> so the app also
  // works below Home Assistant's ingress path.
  base: './',
  build: {
    // Build straight into the Go package that embeds it (go:embed, see
    // internal/webui/webui.go) so `task build` produces one binary with
    // the frontend baked in.
    outDir: '../internal/webui/dist',
    emptyOutDir: true,
  },
  test: {
    environment: 'jsdom',
    globals: true,
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
    },
  },
})
