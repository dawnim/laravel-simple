import { ref } from 'vue'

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
    } finally {
      if (version === current) loading.value = false
    }
  }
  return { data, loading, load }
}
