import { hash } from 'node:crypto'
import { existsSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import laravel from 'laravel-vite-plugin'

const root = fileURLToPath(new URL('..', import.meta.url))
const worker = root + 'public/sw.js'

export default defineConfig({
  root,
  define: {
    'import.meta.env.VITE_SW_VERSION': JSON.stringify(
      existsSync(worker) ? hash('sha256', readFileSync(worker)).slice(0, 12) : ''
    )
  },
  plugins: [
    laravel({
      input: ['admin/src/main.ts', 'resources/js/main.ts', 'resources/js/style.css'],
      hotFile: root + 'public/hot',
      refresh: [root + 'resources/views/**']
    }),
    vue()
  ],
  build: { emptyOutDir: true },
  resolve: { dedupe: ['vue', 'vue-router', 'element-plus'] },
  server: { host: '127.0.0.1' }
})
