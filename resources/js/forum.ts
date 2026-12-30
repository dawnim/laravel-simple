import { site } from './platform'
import { computed, ref, reactive, shallowRef, watch } from 'vue'
import { locale, t } from './i18n'
import { token, viewer } from './session'
import type { Profile, Layout, Topic, Reply } from './types'
import { api, bbs } from './api/request'

export const muteNotice = ref('')
watch([() => viewer.value?.muted_until, locale], ([until], _, cleanup) => {
  muteNotice.value = ''
  if (!until || until * 1000 <= Date.now()) return
  muteNotice.value = t('禁言至 {time}', {
    time: new Date(until * 1000).toLocaleString(locale.value)
  })
  const timer = window.setTimeout(() => (muteNotice.value = ''), until * 1000 - Date.now())
  cleanup(() => clearTimeout(timer))
})
const emptyUnread = { notifications: 0, messages: 0, lobby_enabled: false }
export const unread = reactive({ ...emptyUnread })
export const layout = ref<Layout>('auto')
const narrow = matchMedia('(max-width: 720px), (pointer: coarse) and (max-height: 520px)')
export const mobile = ref(narrow.matches)
export const keyboardHeights = new Map<number, number>()
export const galleryMode = computed(() =>
  layout.value === 'auto' ? (mobile.value ? 'square' : 'compact') : layout.value
)
narrow.onchange = (e) => (mobile.value = e.matches)
export const toast = ref('')
export const photos = shallowRef<string[]>([])
export const current = ref(0)
watch(viewer, (user) => {
  if (user) return
  Object.assign(unread, emptyUnread)
  localStorage.removeItem('bbs.viewer')
  layout.value = 'auto'
  photos.value = []
})
let timer: number
export function notice(message: string) {
  toast.value = message
  clearTimeout(timer)
  timer = window.setTimeout(() => (toast.value = ''), 2800)
}
export function openImages(images: string[], index = 0) {
  photos.value = images
  current.value = index
}
export const moderator = computed(() => viewer.value?.moderator === 1 && !muteNotice.value)
export async function ban(user: Profile) {
  if (!confirm(t('确认封禁 {name}？该账号将立即退出，无法再次登录。', { name: user.name }))) return
  await api('/users/' + user.id + '/ban', 'POST')
  notice(t('账号已封禁'))
}
export function boardName(name: string) {
  return name === '综合讨论' ? t('综合讨论') : name
}
const relative = computed(() => new Intl.RelativeTimeFormat(locale.value))
export function time(sec: number) {
  const m = Math.floor((Date.now() / 1000 - sec) / 60)
  if (m < 1) return t('刚刚')
  if (m < 60) return relative.value.format(-m, 'minute')
  if (m < 1440) return relative.value.format(-Math.floor(m / 60), 'hour')
  return new Date(sec * 1000).toLocaleDateString(locale.value)
}

export function initialPage<T>() {
  const node = document.getElementById('forum-data')
  if (!node) return
  node.remove()
  return JSON.parse(node.textContent!) as T
}

export async function refreshUnread() {
  const user = viewer.value
  if (!user) return
  const { muted_until, moderator, balance, ...counts } = await bbs.unread()
  if (viewer.value !== user) return
  Object.assign(user, { muted_until, moderator, balance })
  Object.assign(unread, counts)
}
export async function loadProfile() {
  if (!token.value) return
  viewer.value = await bbs.profile()
  localStorage.setItem('bbs.viewer', String(viewer.value.id))
  layout.value = (localStorage.getItem('bbs.layout.' + viewer.value.id) || 'auto') as Layout
}
export function imageURLs(resource: 'topics' | 'replies', post: Topic | Reply) {
  return (
    post.image_ids
      ?.filter((id) => !('inline_ids' in post && post.inline_ids?.includes(id)))
      .map((id) => site + '/api/bbs/' + resource + '/' + post.id + '/attachments/' + id) || []
  )
}
export async function markNotice(id: number) {
  await api('/notifications/' + id + '/read', 'PUT')
  await refreshUnread()
}
