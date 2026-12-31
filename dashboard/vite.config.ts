import { defineConfig } from 'vite'

export default defineConfig({
  build: { assetsInlineLimit: 0, outDir: '../internal/dashboard/dist', emptyOutDir: true },
  publicDir: false,
})
