import { uploadFiles } from '@dawnim/laravel-admin/media'
import { locale, t } from '../i18n'
import { site } from '../platform'
import { token, login, setSession } from '../session'
import { community } from './community'

export async function api<T>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const url = path.startsWith('/api/') ? path : '/api/bbs' + path
  const headers = new Headers({ Accept: 'application/json', 'Accept-Language': locale.value })
  const session = token.value
  const authenticated = session && url !== '/api/login' && url !== '/api/register'
  if (authenticated) headers.set('Authorization', 'Bearer ' + session)
  const form = data instanceof FormData
  if (data && !form) headers.set('Content-Type', 'application/json')
  const response = await fetch(site + url, {
    method,
    headers,
    body: form ? data : JSON.stringify(data),
    signal: form ? undefined : AbortSignal.timeout(15000)
  })
  if (!response.ok) {
    if (response.status === 401 && authenticated && token.value === session) {
      await setSession('')
      login.value = true
    }
    if (response.status === 404) throw new DOMException(t('内容不存在或已被移除'), 'NotFoundError')
    const error = await response.json().catch(() => ({}))
    const message = error.message || t('请求失败，请稍后重试')
    if (response.status === 403) throw new DOMException(message, 'NotAllowedError')
    throw new Error(message)
  }
  const file =
    path.split('?', 1)[0].endsWith('/download') ||
    (url.startsWith('/api/bbs/messages/') && url.includes('/attachments/'))
  const result =
    response.status === 204 ? undefined : file ? await response.blob() : await response.json()
  if (session !== token.value) throw new Error(t('请重新登录'))
  if (result === undefined) return result
  if (file) return URL.createObjectURL(result) as T
  return url.startsWith('/api/attachments') ? result.data : result
}

export function upload(files: File[]) {
  const session = token.value
  return uploadFiles((path, config) => {
    if (session !== token.value) throw new Error(t('请重新登录'))
    return api('/api' + path, 'POST', config.data)
  }, files)
}
export const bbs = community(api)
