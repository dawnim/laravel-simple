<script setup lang="ts">
  import { computed } from 'vue'
  import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
  import { t } from '../i18n'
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
  <nav class="row pager" :aria-label="t('分页')" v-if="last > 1">
    <button :aria-label="t('上一页')" :disabled="page <= 1" @click="$emit('go', page - 1)">
      <ChevronLeft />
    </button>
    <button
      v-for="n in pages"
      :key="n"
      :class="{ active: n === page }"
      :aria-current="n === page ? 'page' : undefined"
      :aria-label="t('第 {n} 页', { n })"
      @click="$emit('go', n)"
    >
      {{ n }}
    </button>
    <button :aria-label="t('下一页')" :disabled="page >= last" @click="$emit('go', page + 1)">
      <ChevronRight />
    </button>
  </nav>
</template>
