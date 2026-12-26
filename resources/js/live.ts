import { ref, watch, type Ref } from 'vue'
import { viewer, token, unread, refreshUnread } from './forum'

export const inLobby = ref(false)
export const resync = ref(0)
export const noticeVersion = ref(0)
export const conversationVersion = ref(0)
export const privateChange = ref<{ id: number }>()
export const online = ref(false)
export const topicChange = ref<{ id: number }>()
export const lobbyChange = ref<{ id: number }>()
export const boardVersion = ref(0)

export function listen() {
  let timer = 0
  const pending = new Set<Ref<number>>()
  function schedule(...updates: Ref<number>[]) {
    if (document.hidden) return
    updates.forEach((signal) => pending.add(signal))
    if (timer) return
    timer = window.setTimeout(async () => {
      timer = 0
      const batch = [...pending]
      pending.clear()
      await refreshUnread().catch(() => {})
      for (const signal of batch) signal.value++
    }, 160 + Math.random() * 180)
  }
  const sync = () => schedule(resync)
  watch(
    () => viewer.value?.id,
    async (id, _, dispose) => {
      if (!id) return
      let closed = false
      let disconnect: () => void
      const poll = window.setInterval(() => {
        if (!online.value) sync()
      }, 12000)
      document.addEventListener('visibilitychange', sync)
      dispose(() => {
        closed = true
        clearInterval(poll)
        clearTimeout(timer)
        timer = 0
        pending.clear()
        document.removeEventListener('visibilitychange', sync)
        disconnect?.()
        online.value = false
      })
      const env = import.meta.env
      if (!env.VITE_REVERB_APP_KEY) return
      const [{ default: Echo }, { default: Pusher }] = await Promise.all([
        import('laravel-echo'),
        import('pusher-js')
      ])
      if (closed) return
      const echo = new Echo({
        broadcaster: 'reverb',
        Pusher,
        namespace: false,
        key: env.VITE_REVERB_APP_KEY,
        wsHost: env.VITE_REVERB_HOST || location.hostname,
        wsPort: Number(env.VITE_REVERB_PORT) || 80,
        wssPort: Number(env.VITE_REVERB_PORT) || 443,
        forceTLS: (env.VITE_REVERB_SCHEME || location.protocol.slice(0, -1)) === 'https',
        enabledTransports: ['ws', 'wss'],
        authEndpoint: '/api/broadcasting/auth',
        auth: { headers: { Authorization: 'Bearer ' + token.value, Accept: 'application/json' } }
      })
      const personal = echo.join('user.' + id)
      personal.here(() => {
        online.value = true
        sync()
      })
      personal.error(sync)
      personal.listen('.bbs.user.changed', () => schedule())
      personal.listen('.bbs.notification.changed', () => schedule(noticeVersion))
      personal.listen('.bbs.message.changed', (change: { id: number }) => {
        privateChange.value = change
        schedule(conversationVersion)
      })
      personal.listen('.bbs.read.changed', () => schedule(noticeVersion, conversationVersion))
      personal.listen('.realtime.resync', sync)
      echo.connector.pusher.connection.bind('state_change', ({ current }: { current: string }) => {
        if (current !== 'connected') online.value = false
      })
      const stopCommunity = watch(online, (ready, _, leave) => {
        if (!ready) return
        echo.private('bbs.community')
          .listen('.bbs.topic.changed', (change: { id: number }) => (topicChange.value = change))
          .listen('.bbs.boards.changed', () => boardVersion.value++)
          .listen('.bbs.lobby.toggled', sync)
        leave(() => echo.leave('bbs.community'))
      }, { flush: 'sync', immediate: true })
      const stop = watch(
        [online, inLobby, () => unread.lobby_enabled],
        ([ready, active, enabled], _, leave) => {
          if (!ready || !active || !enabled) return
          echo
            .private('bbs.lobby')
            .subscribed(sync)
            .listen('.bbs.lobby.changed', (change: { id: number }) => (lobbyChange.value = change))
            .listen('.realtime.closed', () => {
              unread.lobby_enabled = false
              sync()
            })
          leave(() => echo.leave('bbs.lobby'))
        },
        { flush: 'sync', immediate: true }
      )
      disconnect = () => {
        stopCommunity()
        stop()
        echo.disconnect()
      }
    },
    { immediate: true }
  )
}
