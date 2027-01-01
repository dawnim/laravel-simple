import { createApp } from 'vue'
import { notice } from './forum'
import { listen } from './realtime'
import './app.css'
import '../../resources/js/styles/voice.css'

const app = createApp({ onLaunch: listen })

app.config.errorHandler = (error: any) => {
  if (!error.errMsg?.includes('cancel'))
    notice(error.message || error.errMsg || '请求失败，请稍后重试')
}

export default app
