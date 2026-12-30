import type { CapacitorConfig } from '@capacitor/cli'
import { loadEnv } from 'vite'

const { VITE_SITE_URL } = loadEnv('production', process.cwd())

export default {
  appId: 'com.tealisle.bbs',
  appName: '青屿社区',
  webDir: 'dist',
  backgroundColor: '#f5f8f7',
  // 本机调试使用 ws，HTTPS WebView 会让 Pusher 强制改用 wss。
  server: { androidScheme: VITE_SITE_URL?.startsWith('http://') ? 'http' : 'https' },
  ios: { contentInset: 'never' }
} satisfies CapacitorConfig
