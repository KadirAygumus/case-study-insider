import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  // The same shortcut for src/ as in tsconfig.json.
  resolve: { alias: { '@': import.meta.dirname + '/src' } },
})
