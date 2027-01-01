import { ref, watch } from 'vue'
import { token } from '../session'
import type { Board, Page, Reply, Topic } from '../types'

// 只在本次会话保留最近访问的数据，不保留页面监听器、计时器或附件地址。
const recent = new Map<string, unknown>()
export const boards = ref<Board[]>([])
watch(
  token,
  () => {
    recent.clear()
    boards.value = []
  },
  { flush: 'sync' }
)

export function usePage<T>(key: string, create: () => T): T {
  const state = (recent.get(key) as T) ?? create()
  recent.delete(key)
  recent.set(key, state)
  if (recent.size > 24) recent.delete(recent.keys().next().value!)
  return state
}

export function useDiscussion(id: number) {
  return usePage('/t/' + id, () => ({
    topic: ref<Topic>(),
    replies: ref<Page<Reply>>(),
    order: ref('asc'),
    own: ref(false)
  }))
}
