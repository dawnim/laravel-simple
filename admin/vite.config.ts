import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import laravel from 'laravel-vite-plugin'

export default defineConfig({
  root: fileURLToPath(new URL('..', import.meta.url)),
  plugins: [
    laravel({
      input: ['admin/src/main.ts', 'resources/js/main.ts'].map(entry => fileURLToPath(new URL('../' + entry, import.meta.url))),
      hotFile: '../public/hot',
      refresh: ['../resources/views/**']
    }),
    vue()
  ],
  build: { emptyOutDir: true },
  resolve: { dedupe: ['vue', 'element-plus'] },
  server: { host: '127.0.0.1' }
})
