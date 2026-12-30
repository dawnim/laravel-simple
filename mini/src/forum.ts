import { sha256 } from '@noble/hashes/sha2.js'
import { bytesToHex } from '@noble/hashes/utils.js'
import { computed, reactive, ref, watch } from 'vue'
import Taro, { useDidShow, useDidHide } from '@tarojs/taro'
import english from '../../lang/en_US.json'
import palettes from '../../resources/js/palettes.json'
import { community } from '../../resources/js/api/community'
import type { Attachment, Profile } from '../../resources/js/types'

export const site = process.env.TARO_APP_SITE_URL!
export const locale = ref<string>(Taro.getStorageSync('language') || 'zh-CN')
export const mode = ref<string>(Taro.getStorageSync('mode') || 'auto')
export const palette = ref<string>(Taro.getStorageSync('palette') || palettes[0].name)
const system = ref(Taro.getSystemInfoSync().theme)
Taro.onThemeChange(({ theme }) => (system.value = theme))
export const theme = computed(() => (mode.value === 'auto' ? system.value || 'light' : mode.value))
export const colors = computed(() => {
  const entry = palettes.find((item) => item.name === palette.value) || palettes[0]
  return { '--brand': theme.value === 'dark' ? entry.dark : entry.light }
})
watch(locale, (value) => Taro.setStorageSync('language', value))
watch(mode, (value) => Taro.setStorageSync('mode', value))
watch(palette, (value) => Taro.setStorageSync('palette', value))

export function t(key: string, values?: Record<string, string | number>) {
  const label = locale.value === 'en-US' ? english[key as keyof typeof english] || key : key
  return values
    ? label.replace(/\{(\w+)\}|:(\w+)/g, (_, k, name) => String(values[k || name]))
    : label
}

export function usePage(title: string | (() => string)) {
  let active = false
  const label = computed(() => (typeof title === 'string' ? t(title) : title()))
  function update() {
    if (!active) return
    const dark = theme.value === 'dark'
    const backgroundColor = dark ? '#111a1b' : '#f4f7f7'
    Taro.setNavigationBarTitle({ title: label.value })
    Taro.setNavigationBarColor({ frontColor: dark ? '#ffffff' : '#000000', backgroundColor })
    Taro.setBackgroundColor({ backgroundColor })
  }
  useDidShow(() => {
    active = true
    update()
  })
  useDidHide(() => {
    active = false
  })
  watch([theme, label], update)
}

export function time(sec: number) {
  const minutes = Math.floor((Date.now() / 1000 - sec) / 60)
  if (minutes < 1) return t('刚刚')
  const en = locale.value === 'en-US'
  if (minutes < 60) return minutes + (en ? 'm ago' : ' 分钟前')
  if (minutes < 1440) return Math.floor(minutes / 60) + (en ? 'h ago' : ' 小时前')
  const day = new Date(sec * 1000)
  return day.getFullYear() + '-' + (day.getMonth() + 1) + '-' + day.getDate()
}

export function notice(text: string) {
  Taro.showToast({ title: t(text), icon: 'none' })
}

export const token = ref<string>(Taro.getStorageSync('bbs.token.' + site) || '')
export const viewer = ref<Profile>()
export const unread = reactive({ notifications: 0, messages: 0, lobby_enabled: false })
export const layout = ref('square')
export const resource = (path: string) => site + (path.startsWith('/api/') ? '' : '/api/bbs') + path
export const mediaURL = (url: string) => (url.startsWith('/') ? site + url : url)

export function auth() {
  if (!token.value) Taro.navigateTo({ url: '/pages/account' })
  else if (!viewer.value) loadProfile().catch((e) => notice(e.message))
  return !!token.value
}

export function setSession(value: string) {
  token.value = value
  Taro.setStorageSync('bbs.token.' + site, value)
  viewer.value = undefined
  layout.value = 'square'
  Object.assign(unread, { notifications: 0, messages: 0, lobby_enabled: false })
  if (!value) Taro.reLaunch({ url: '/pages/home' })
}

// 过期会话清空页面栈，旧请求不能覆盖新账号的状态。
function checkSession(session: string, status?: number) {
  if (session && session === token.value && status === 401) setSession('')
  if (session !== token.value) throw new Error(t('请重新登录'))
}

function headers(): Record<string, string> {
  const header: Record<string, string> = {
    Accept: 'application/json',
    'Accept-Language': locale.value
  }
  if (token.value) header.Authorization = 'Bearer ' + token.value
  return header
}

export async function api<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const session = token.value
  const header = headers()
  if (method === 'PATCH') {
    header['X-HTTP-Method-Override'] = method
    method = 'POST'
  }
  const response = await Taro.request({
    url: resource(path),
    method: method as Taro.request.Option['method'],
    header,
    data: data as Record<string, unknown>,
    timeout: 15000
  })
  checkSession(session, response.statusCode)
  if (response.statusCode >= 400) {
    throw Object.assign(new Error(response.data?.message || t('请求失败，请稍后重试')), {
      status: response.statusCode
    })
  }
  return path.startsWith('/api/attachments') ? response.data?.data : response.data
}

export const bbs = community(api)

export async function refreshUnread() {
  if (!viewer.value) return
  const { notifications, messages, lobby_enabled, muted_until, moderator, balance } =
    await bbs.unread()
  Object.assign(unread, { notifications, messages, lobby_enabled })
  Object.assign(viewer.value!, { muted_until, moderator, balance })
}

export async function loadProfile() {
  if (!token.value) return
  viewer.value = await bbs.profile()
  layout.value = Taro.getStorageSync('bbs.layout.' + viewer.value.id) || 'square'
}

export async function download(path: string) {
  const session = token.value
  const file = await Taro.downloadFile({ url: resource(path), header: headers() })
  checkSession(session, file.statusCode)
  if (file.statusCode !== 200) throw new Error(t('文件下载失败'))
  return file.tempFilePath
}

async function sendFile(endpoint: string, path: string, formData: Record<string, string>) {
  const session = token.value
  const response = await Taro.uploadFile({
    url: resource(endpoint),
    filePath: path,
    name: 'file',
    header: headers(),
    formData,
    timeout: 120000
  })
  checkSession(session, response.statusCode)
  const result = response.data && JSON.parse(response.data)
  if (response.statusCode >= 400) throw new Error(result?.message || t('上传失败'))
  return result?.data
}

export async function upload(path: string, name: string, session: string): Promise<Attachment> {
  checkSession(session)
  const fs = Taro.getFileSystemManager()
  const size = Number(fs.statSync(path).size)
  const block = 2 * 1024 * 1024
  const hash = sha256.create()
  for (let start = 0; start < size; start += block)
    hash.update(
      new Uint8Array(
        fs.readFileSync(path, undefined, start, Math.min(block, size - start)) as ArrayBuffer
      )
    )
  const info = { name, size, sha256: bytesToHex(hash.digest()) }
  const url = '/api/attachments'
  const { items } = await api<{ items: Attachment[] }>(url + '/preflight', 'POST', {
    files: [info]
  })
  if (items[0]) return items[0]
  if (size <= 8 * 1024 * 1024) return sendFile(url, path, { name, sha256: info.sha256 })

  const base = url + '/uploads'
  const { parts, uploaded, part_size } = await api<{
    parts: number
    uploaded: number[]
    part_size: number
  }>(base, 'POST', info)
  const part = Taro.env.USER_DATA_PATH + '/' + info.sha256 + '.part'
  for (let i = 0; i < parts; i++) {
    if (uploaded.includes(i)) continue
    fs.writeFileSync(
      part,
      fs.readFileSync(path, undefined, i * part_size, Math.min(part_size, size - i * part_size))
    )
    try {
      await sendFile(base + '/' + info.sha256 + '/' + i, part, { size: String(size) })
    } finally {
      fs.unlinkSync(part)
    }
  }
  return api(base + '/complete', 'POST', info)
}

export async function photos(limit: number) {
  const session = token.value
  const selected = await Taro.chooseMedia({ count: limit, mediaType: ['image'] })
  const files: Attachment[] = []
  for (const item of selected.tempFiles) {
    const file = await upload(item.tempFilePath, item.tempFilePath.split('/').pop()!, session)
    if (!files.some((f) => f.id === file.id)) files.push(file)
  }
  return files
}
