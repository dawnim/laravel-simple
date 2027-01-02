import { createApp, watch } from 'vue'
import Taro from '@tarojs/taro'
import { hooks } from '@tarojs/shared'
import { current, notice, token } from './forum'
import { activity } from './activity'
import { listen } from './realtime'
import './app.css'
import '../../resources/js/styles/voice.css'

const app = createApp({
  onLaunch() {
    listen()
    activity()
    watch(current, () => activity())
    hooks.tap('dispatchTaroEventFinish', ({ type }) => {
      if (type === 'tap' || type === 'input') activity.interact()
    })
    watch(token, (value) => {
      if (value) activity()
    })
    Taro.onError(() => activity('js_error'))
    Taro.onUnhandledRejection(() => activity('unhandled_rejection'))
  }
})

app.config.errorHandler = (error: any) => {
  if (!error.errMsg?.includes('cancel')) {
    activity('js_error')
    notice(error.message || error.errMsg || '请求失败，请稍后重试')
  }
}

export default app
