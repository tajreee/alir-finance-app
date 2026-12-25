import { fileURLToPath, URL } from 'node:url'

import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  server: {
    port: 5173,
    strictPort: true, // the gateway only knows this address
    // The browser sees one address for the app and the API, as it would in
    // production. So the refresh cookie belongs to the same site.
    proxy: { '/api': process.env.GATEWAY_URL ?? 'http://127.0.0.1:8000' },
  },
})
