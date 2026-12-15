import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// BASE_PATH=/sharks/ no GitHub Pages; "/" quando o servidor Go entrega o frontend.
// Em desenvolvimento, /api (inclusive o WebSocket) vai para o servidor Go local.
export default defineConfig({
  base: process.env.BASE_PATH || '/',
  plugins: [react(), tailwindcss()],
  server: {
    proxy: { '/api': { target: process.env.API_PROXY || 'http://localhost:8080', ws: true } },
  },
})
