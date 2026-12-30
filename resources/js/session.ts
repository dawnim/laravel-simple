import { ref } from 'vue'
import type { Profile } from './types'
import { device } from './platform'

export const viewer = ref<Profile>()
export const login = ref(false)
export const token = ref('')
export async function setSession(value: string) {
  const previous = token.value
  if (!value) {
    token.value = ''
    viewer.value = undefined
  }
  if (device.app) await device.app.saveToken(value)
  else if (value) localStorage.setItem('bbs.token', value)
  else if (localStorage.getItem('bbs.token') === previous) localStorage.removeItem('bbs.token')
  if (value) token.value = value
}
export function requireLogin() {
  if (!viewer.value) login.value = true
  return !!viewer.value
}
