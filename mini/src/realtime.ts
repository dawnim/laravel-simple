import Taro from '@tarojs/taro'
import { activity } from './activity'
import { ref, shallowRef, watch } from 'vue'
import { api, forgetTopic, loadProfile, refreshUnread, token, unread, viewer } from './forum'

export const revision = ref(0)
export const readRevision = ref(0)
export const topicsChanged = shallowRef(new Set<number>())
export const inLobby = ref(false)
export const messageChange = shallowRef<{ id: number }>()
const key = process.env.TARO_APP_REVERB_APP_KEY
const url = process.env.TARO_APP_REVERB_URL + '/app/' + key + '?protocol=7&client=weapp&version=1'

export function listen() {
  const foreground = ref(true)
  Taro.onAppHide(() => {
    foreground.value = false
  })
  Taro.onAppShow(() => {
    foreground.value = true
    activity()
  })
  Taro.onNetworkStatusChange(({ isConnected }) => {
    if (isConnected && foreground.value) {
      activity()
      loadProfile()
    }
  })
  // 冷启动断网时保留会话，资料恢复后再连接实时消息。
  watch(
    () => foreground.value && !viewer.value && token.value,
    (session, _, cleanup) => {
      if (!session) return
      loadProfile()
      const retry = setInterval(loadProfile, 12000)
      cleanup(() => clearInterval(retry))
    },
    { immediate: true }
  )
  watch(
    () => foreground.value && viewer.value?.unique_id,
    (id, _, cleanup) => {
      if (!id) return
      let active = true
      let ready = false
      let socket: Taro.SocketTask | undefined
      let pending: ReturnType<typeof setTimeout> | undefined
      let leaveLobby: (() => void) | undefined
      let topics = new Set<number>()
      let inbox = false
      let receipts = false

      function sync(topic?: number) {
        if (!active) return
        // 审核事件带主题 ID，个人互动和断线重连用 0 刷新正在查看的主题。
        if (topic !== undefined) topics.add(topic)
        if (!topic) inbox = true
        if (topic === 0) receipts = true
        if (pending) return
        pending = setTimeout(() => {
          pending = undefined
          if (topics.size) {
            topicsChanged.value = topics
            topics = new Set()
          }
          if (inbox) {
            inbox = false
            revision.value++
            refreshUnread().catch(() => {})
          }
          if (receipts) {
            receipts = false
            readRevision.value++
          }
        }, 200)
      }
      async function connect() {
        if (!key || socket) return
        const task = await Taro.connectSocket({ url })
        if (!active) return task.close({})
        socket = task
        const personal = 'presence-user.' + id
        let socket_id = ''
        const send = (event: string, data = {}) =>
          task.send({ data: JSON.stringify({ event, data }) })
        async function subscribe(channel: string) {
          const auth = await api<object>('/api/broadcasting/auth', 'POST', {
            socket_id,
            channel_name: channel
          })
          if (socket !== task || (channel === 'private-bbs.lobby' && !inLobby.value)) return
          await send('pusher:subscribe', { channel, ...auth })
        }
        task.onMessage(({ data }) => {
          if (socket !== task) return
          const msg = JSON.parse(String(data))
          if (msg.event === 'pusher:ping') return send('pusher:pong')
          if (msg.event === 'pusher:connection_established') {
            socket_id = JSON.parse(msg.data).socket_id
            return subscribe(personal).catch(() => task.close({}))
          }
          if (msg.event === 'pusher_internal:subscription_succeeded' && msg.channel === personal) {
            ready = true
            subscribe('private-bbs.community').catch(() => task.close({}))
            leaveLobby = watch(
              () => inLobby.value && unread.lobby_enabled,
              (join, _, leave) => {
                if (!join) return
                subscribe('private-bbs.lobby').catch(() => task.close({}))
                leave(() => {
                  if (socket === task) send('pusher:unsubscribe', { channel: 'private-bbs.lobby' })
                })
              },
              { immediate: true }
            )
            sync()
          }
          if (msg.event === 'bbs.read.changed') receipts = true
          if (msg.event === 'bbs.lobby.changed' || msg.event === 'bbs.message.changed') {
            messageChange.value = typeof msg.data === 'string' ? JSON.parse(msg.data) : msg.data
            sync()
          } else if (msg.event === 'bbs.topic.changed') {
            const data = typeof msg.data === 'string' ? JSON.parse(msg.data) : msg.data
            forgetTopic(data.id)
            sync(data.id)
          } else if (msg.event === 'bbs.notification.changed' || msg.event === 'realtime.resync') {
            sync(0)
          } else if (msg.event.startsWith('bbs.') || msg.event.startsWith('realtime.')) sync()
        })
        task.onClose(() => {
          socket = undefined
          ready = false
          leaveLobby?.()
        })
      }
      // 后台不维持长连接。未配置 Reverb 或重连期间按游标补拉。
      const retry = setInterval(() => {
        if (!ready) {
          sync(0)
          connect().catch(() => sync())
        }
      }, 12000)
      sync()
      connect().catch(() => sync())
      cleanup(() => {
        active = false
        clearInterval(retry)
        clearTimeout(pending)
        socket?.close({})
        socket = undefined
        leaveLobby?.()
      })
    },
    { immediate: true }
  )
}
