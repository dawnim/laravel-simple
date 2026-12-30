import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd())
  const site = new URL(env.VITE_SITE_URL || 'https://tealisle.com')
  if (site.protocol !== 'https:' && !['localhost', '127.0.0.1'].includes(site.hostname))
    throw new Error('VITE_SITE_URL 请使用 HTTPS')

  return {
    plugins: [vue()],
    define: {
      'import.meta.env.VITE_SITE_URL': JSON.stringify(site.origin),
      'import.meta.env.VITE_REVERB_URL': JSON.stringify(env.VITE_REVERB_URL || site.origin)
    },
    server: { fs: { allow: ['..'] } },
    resolve: { dedupe: ['vue', 'vue-router'] },
    build: {
      target: 'es2022',
      rollupOptions: {
        input: ['index.html', 'mermaid.js'],
        output: {
          entryFileNames: (chunk) =>
            chunk.name === 'mermaid' ? 'mermaid.js' : 'assets/[name]-[hash].js'
        }
      }
    }
  }
})
