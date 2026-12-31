import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { existsSync, readFileSync } from 'node:fs'

export default defineConfig(({ command, mode }) => {
  const env = loadEnv(mode, process.cwd())
  if (command === 'build' && !env.VITE_SITE_URL)
    throw new Error('请在 mobile/.env.local 中设置 VITE_SITE_URL')
  const site = new URL(env.VITE_SITE_URL || 'http://127.0.0.1:8000')
  if (site.protocol !== 'https:' && !['localhost', '127.0.0.1'].includes(site.hostname))
    throw new Error('VITE_SITE_URL 请使用 HTTPS')

  return {
    plugins: [vue()],
    define: {
      'import.meta.env.HOT_PUBLIC_KEY': JSON.stringify(
        existsSync('keys/public.pem')
          ? readFileSync('keys/public.pem', 'utf8').replace(/-----[^-]+-----|\s/g, '')
          : ''
      ),
      'import.meta.env.HOT_NOTES': JSON.stringify(process.env.HOT_NOTES || ''),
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
