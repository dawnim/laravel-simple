import { ref, reactive, shallowRef, watch } from 'vue'
import { uploadFiles, type Attachment } from '@dawnim/laravel-admin/media'

export interface Profile {
  id: number
  unique_id?: string
  name: string
  username: string
  avatar: string
  email?: string
  muted_until?: number | null
}
export interface Board {
  id: number
  name: string
  description: string
  icon: string
}
export interface Page<T> {
  items: T[]
  total: number
  per_page: number
  page: number
}
export interface Quote {
  id: number
  name: string
  content: string
}
export interface Topic {
  id: number
  board_id: number
  board_name: string
  board_icon: string
  region?: string
  title?: string
  page_title?: string
  text: string
  content?: string
  author: Profile
  image_ids: number[]
  mentions: Record<string, Profile>
  created_at: number
  pinned_at?: number
  locked_at?: number
  view_count: number
  reply_count: number
  like_count: number
  favorite_count: number
  liked: boolean
  favorited: boolean
}
export interface Reply {
  id: number
  topic_id: number
  topic_title: string
  content: string
  image_ids: number[]
  author: Profile
  created_at: number
  deleted_at?: number
  quote?: Quote
  reply_to_id?: number
  is_quote: boolean
  mentions: Record<string, Profile>
}
export interface Message {
  id: number
  conversation_id: string
  sender: Profile
  request_id: string
  content: string
  attachments: Attachment[]
  reply_to_id?: number
  is_quote: boolean
  quote?: Quote
  created_at: number
  hidden_at?: number
  recalled_at?: number
}
export interface Conversation {
  id: string
  peer?: Profile
  last_message?: Message
  unread_count: number
  last_read_id: number
  first_unread_id: number
  blocked: boolean
}
export type Layout = 'auto' | 'compact' | 'square'
export const viewer = ref<Profile>()
export const muteNotice = ref('')
watch(
  () => viewer.value?.muted_until,
  (until, _, cleanup) => {
    muteNotice.value = ''
    if (!until || until * 1000 <= Date.now()) return
    muteNotice.value = '禁言至 ' + new Date(until * 1000).toLocaleString('zh-CN')
    const timer = window.setTimeout(() => (muteNotice.value = ''), until * 1000 - Date.now())
    cleanup(() => clearTimeout(timer))
  }
)
export const unread = reactive({ notifications: 0, messages: 0, lobby_enabled: false })
export const login = ref(false)
export const layout = ref<Layout>('auto')
export const mobile = ref(matchMedia('(max-width: 720px)').matches)
matchMedia('(max-width: 720px)').onchange = (e) => (mobile.value = e.matches)
export const toast = ref('')
export const token = ref(localStorage.getItem('bbs.token') || '')
export const photos = shallowRef<string[]>([])
export const current = ref(0)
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
export function requireLogin() {
  if (!viewer.value) login.value = true
  return !!viewer.value
}
export function time(sec: number) {
  const m = Math.floor((Date.now() / 1000 - sec) / 60)
  return m < 1
    ? '刚刚'
    : m < 60
      ? m + ' 分钟前'
      : m < 1440
        ? Math.floor(m / 60) + ' 小时前'
        : new Date(sec * 1000).toLocaleDateString('zh-CN')
}

export async function api<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const url = path.startsWith('/api/') ? path : '/api/bbs' + path
  const headers = new Headers({ Accept: 'application/json' })
  if (token.value) headers.set('Authorization', 'Bearer ' + token.value)
  const form = data instanceof FormData
  if (data && !form) headers.set('Content-Type', 'application/json')
  const response = await fetch(url, { method, headers, body: form ? data : JSON.stringify(data) })
  if (!response.ok) {
    if (response.status === 401 && token.value) {
      localStorage.removeItem('bbs.token')
      token.value = ''
      viewer.value = undefined
      login.value = true
    }
    if (response.status === 404) throw new DOMException('内容不存在或已被移除', 'NotFoundError')
    const error = await response.json().catch(() => ({}))
    throw new Error(error.message || '请求失败，请稍后重试')
  }
  if (response.status === 204) return undefined as T
  if (path.endsWith('/download') || (path.startsWith('/messages/') && path.includes('/attachments/')))
    return URL.createObjectURL(await response.blob()) as T
  const result = await response.json()
  return url.startsWith('/api/attachments') ? result.data : result
}

export function upload(files: File[]) {
  return uploadFiles((path, config) => api('/api' + path, 'POST', config.data), files)
}
export function initialPage<T>() {
  const node = document.getElementById('forum-data')
  if (!node) return
  node.remove()
  return JSON.parse(node.textContent!) as T
}

export async function loadBoards() {
  return (await api<{ items: Board[] }>('/boards')).items
}
export async function refreshUnread() {
  const user = viewer.value
  if (!user) return
  const { muted_until, ...counts } = await api<typeof unread & Pick<Profile, 'muted_until'>>('/unread')
  if (viewer.value !== user) return
  user.muted_until = muted_until
  Object.assign(unread, counts)
}
export async function loadProfile() {
  if (!token.value) return
  viewer.value = await api<Profile>('/api/profile')
  layout.value = (localStorage.getItem('bbs.layout.' + viewer.value.id) || 'auto') as Layout
  await refreshUnread()
}
export function imageURLs(resource: 'topics' | 'replies', post: Topic | Reply) {
  return post.image_ids?.map((id) => '/api/bbs/' + resource + '/' + post.id + '/attachments/' + id) || []
}
export async function markNotice(id: number) {
  await api('/notifications/' + id + '/read', 'PUT')
  await refreshUnread()
}
