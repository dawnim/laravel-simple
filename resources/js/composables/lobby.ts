import { ref, onScopeDispose } from 'vue'
import type { community } from '../api/community'
import type { Page, Profile } from '../types'

export const lobbyOptions = {
  lobby_mute: '普通消息不提醒',
  lobby_mention_mute: '@我的消息不提醒'
} as const

// 网页、App 和小程序共用分页和开关。仅在设置页可见时刷新在线名单。
export function useLobby(bbs: ReturnType<typeof community>) {
  const profile = ref<Profile>()
  const members = ref<Page<Profile>>()
  const saving = ref(false)
  const error = ref('')
  let timer: ReturnType<typeof setInterval>
  let request = 0

  async function load(page = members.value?.page || 1) {
    const id = ++request
    try {
      const result = await bbs.online(page)
      if (id !== request) return
      members.value = result
      error.value = ''
    } catch (e) {
      if (id === request) error.value = (e as Error).message
    }
  }
  function pause() {
    clearInterval(timer)
    request++
  }
  onScopeDispose(pause)
  async function resume() {
    pause()
    void load()
    timer = setInterval(() => load(), 15000)
    profile.value = await bbs.profile()
  }
  async function toggle(key: keyof typeof lobbyOptions) {
    if (!profile.value || saving.value) return
    saving.value = true
    try {
      profile.value = await bbs.lobbyMute(key, !profile.value[key])
    } finally {
      saving.value = false
    }
  }
  return { profile, members, saving, error, toggle, load, pause, resume }
}
