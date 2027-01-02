export type ClientError =
  | 'location_timeout'
  | 'location_unavailable'
  | 'place_lookup'
  | 'update_download'
  | 'update_verify'
  | 'update_rollback'
  | 'native_plugin'
  | 'js_error'
  | 'unhandled_rejection'

// 同一会话在前台恢复时最多每 15 分钟上报一次。登录、跨日和新版本启动立即上报。
export function createActivity(
  token: { value: string },
  send: (session: string, code?: ClientError, version?: string) => Promise<number | undefined>
) {
  let nextReport = 0
  let nextDay = Infinity
  let lastSession: string | undefined
  let pending: string | undefined
  const errors = new Map<ClientError, number>()

  async function report(code?: ClientError, version?: string) {
    const session = token.value
    const now = Date.now()
    if (code) {
      if (now < (errors.get(code) || 0)) return
      errors.set(code, now + 60_000)
    } else {
      if (pending === session || (lastSession === session && now < nextReport)) return
      pending = session
    }
    try {
      const remaining = await send(session, code, version)
      if (remaining && session === token.value) {
        // 用站点剩余秒数计算次日，不依赖设备时区。
        const received = Date.now()
        nextDay = received + remaining * 1000
        nextReport = Math.min(nextDay, received + 900_000)
        lastSession = session
      }
    } catch {
      // 统计故障不影响启动和登录，下一次恢复前台或联网时重试。
    } finally {
      if (!code && pending === session) pending = undefined
    }
  }
  report.interact = () => {
    if (Date.now() < nextDay) return
    nextDay = Date.now() + 60_000 // 跨日请求失败时避免每次按键都重试。
    return report()
  }
  return report
}
