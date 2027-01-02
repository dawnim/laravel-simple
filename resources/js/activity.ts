import { watch } from 'vue'
import { createActivity, type ClientError } from './api/activity'
import { systemLanguage } from './i18n'
import { site } from './platform'
import { token } from './session'

// 热更新发生在首屏之前，只有应用启动成功后才发送。
const startup = new Map<ClientError, string | undefined>()
let report: ReturnType<typeof createActivity> | undefined

export function reportError(code: ClientError, version?: string) {
  if (report) report(code, version)
  else startup.set(code, version)
}

export function startActivity(device: () => Promise<object>) {
  const send = createActivity(token, async (session, error_code, error_version) => {
    // 不经过业务请求的 401 处理，避免统计接口清空登录状态。
    const headers = new Headers({ 'Content-Type': 'application/json' })
    if (session) headers.set('Authorization', 'Bearer ' + session)
    const response = await fetch(site + '/api/device-activity', {
      method: 'POST',
      referrerPolicy: 'no-referrer',
      headers,
      body: JSON.stringify({
        ...(await device()),
        language: systemLanguage.value,
        timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        error_code,
        error_version
      }),
      signal: AbortSignal.timeout(8000)
    })
    if (response.ok) return (await response.json()).day_remaining
  })
  report = send
  function resume() {
    if (document.hidden || !navigator.onLine) return
    send()
    for (const [code, version] of startup) send(code, version)
    startup.clear()
  }
  document.addEventListener('pointerdown', send.interact)
  document.addEventListener('keydown', send.interact)
  window.addEventListener('online', resume)
  document.addEventListener('visibilitychange', resume)
  window.addEventListener('error', () => reportError('js_error'))
  window.addEventListener('unhandledrejection', () => reportError('unhandled_rejection'))
  watch(token, (value) => {
    if (value) resume()
  })
  resume()
  return resume
}
