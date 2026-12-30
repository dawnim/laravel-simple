import { createApp } from 'vue'
import { loadProfile, notice } from './forum'
import { listen } from './realtime'
import './app.css'

const app = createApp({
  onLaunch() {
    listen()
    loadProfile().catch((e) => notice(e.message))
  }
})

app.config.errorHandler = (error: any) => {
  if (!error.errMsg?.includes('cancel'))
    notice(error.message || error.errMsg || '请求失败，请稍后重试')
}

export default app
