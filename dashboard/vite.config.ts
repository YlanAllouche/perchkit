import { defineConfig } from 'vite'

export default defineConfig({
  build: { outDir: '../internal/dashboard/dist', emptyOutDir: true },
  publicDir: false,
})
