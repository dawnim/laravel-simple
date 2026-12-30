import { getCurrentScope, onScopeDispose, reactive } from 'vue'
import { isImage, type Attachment } from '@dawnim/laravel-admin/media'
import { api } from '../api/request'
import { type Page } from '../types'

type FileInfo = Pick<Attachment, 'id' | 'name' | 'mime'>
export type FileChip = FileInfo & {
  url: string
  size?: number
  original?: string
  inline?: boolean
}

export function useAttachments(full = false) {
  const scope = getCurrentScope()!
  const cache = reactive(new Map<number, FileChip>())
  function release(file: FileChip) {
    if (file.url.startsWith('blob:')) URL.revokeObjectURL(file.url)
    if (file.original) URL.revokeObjectURL(file.original)
  }
  onScopeDispose(() => cache.forEach(release))

  async function chip(file: FileInfo) {
    if (!cache.has(file.id)) {
      const url = isImage(file.mime)
        ? await api<string>(`/api/attachments/${file.id}/download${full ? '' : '?thumb=1'}`)
        : ''
      if (!scope.active || cache.has(file.id)) URL.revokeObjectURL(url)
      if (!cache.has(file.id)) cache.set(file.id, { ...file, url })
    }
    return cache.get(file.id)!
  }

  async function list(keyword = '', page = 1, images = true) {
    const data = await api<Page<Attachment>>(
      `/api/attachments?images=${images}&per_page=12&page=${page}&keyword=${encodeURIComponent(keyword)}`
    )
    return { items: await Promise.all(data.items.map(chip)), total: data.total }
  }

  async function remove(id: number) {
    await api('/api/attachments/' + id, 'DELETE')
    const file = cache.get(id)
    if (file) release(file)
    cache.delete(id)
  }
  return { cache, chip, list, remove }
}
