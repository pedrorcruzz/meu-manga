import { tanstackStart } from '@tanstack/react-start/plugin/vite'
import { defineConfig } from 'vite'
import viteReact from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// O backend Go serve a API e, em produção, também esta UI (build SPA estático
// embutido no binário). Em dev, o Vite roda em :3000 e faz proxy de /api.
// 127.0.0.1 em vez de localhost: o backend só escuta no IPv4 de loopback.
const BACKEND = process.env.MM_BACKEND ?? 'http://127.0.0.1:8080'

export default defineConfig({
  server: {
    port: 3000,
    proxy: {
      '/api': { target: BACKEND, changeOrigin: true },
    },
  },
  resolve: {
    tsconfigPaths: true,
  },
  plugins: [
    tailwindcss(),
    // SPA: gera HTML/JS estático (dist/client), sem servidor Node em produção
    tanstackStart({ srcDirectory: 'src', spa: { enabled: true } }),
    viteReact(),
  ],
})
