import { ref } from 'vue'

export function unavailable(error: unknown) {
  return error instanceof DOMException && ['NotFoundError', 'NotAllowedError'].includes(error.name)
}

// 分页、筛选和实时刷新可能同时请求同一列表，只接受最后一次请求的结果。
export function useList<T>(request: () => Promise<T>) {
  const data = ref<T>()
  const loading = ref(false)
  let version = 0
  async function load() {
    const current = ++version
    loading.value = true
    try {
      const result = await request()
      if (version === current) data.value = result
    } catch (error) {
      if (version === current && unavailable(error)) data.value = undefined
      throw error
    } finally {
      if (version === current) loading.value = false
    }
  }
  return { data, loading, load }
}
