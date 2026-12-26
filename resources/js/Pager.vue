<script setup lang="ts">
  import { computed } from 'vue'
  import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
  const props = defineProps<{ page: number; per_page: number; total: number }>()
  defineEmits<{ go: [n: number] }>()
  const last = computed(() => Math.ceil(props.total / props.per_page))
  const pages = computed(() =>
    Array.from(
      { length: Math.min(last.value, 5) },
      (_, i) => Math.max(1, Math.min(props.page - 2, last.value - 4)) + i
    )
  )
</script>
<template>
  <nav class="row pager" aria-label="分页" v-if="last > 1">
    <button aria-label="上一页" :disabled="page <= 1" @click="$emit('go', page - 1)"><ChevronLeft /></button>
    <button v-for="n in pages" :key="n" :class="{ active: n === page }" @click="$emit('go', n)">{{ n }}</button>
    <button aria-label="下一页" :disabled="page >= last" @click="$emit('go', page + 1)">
      <ChevronRight />
    </button>
  </nav>
</template>
