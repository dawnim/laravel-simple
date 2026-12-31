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
  plugins: {
    CapacitorUpdater: {
      autoUpdate: false,
      appReadyTimeout: 20000, // 留出启动时恢复会话的 15 秒请求超时
      statsUrl: '',
      httpsOnly: !VITE_SITE_URL?.startsWith('http://')
    }
  },
  ios: { contentInset: 'never' }
} satisfies CapacitorConfig
