<script setup lang="ts">
  import { ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { ChevronLeft, Ellipsis } from 'lucide-vue-next'
  import { mobile } from '../forum'
  import { t } from '../i18n'

  const props = defineProps<{ fallback?: string }>()
  const router = useRouter()
  const menu = ref<HTMLDetailsElement>()
  function back() {
    if (history.state?.back) router.back()
    else router.replace(props.fallback || '/')
  }
</script>

<template>
  <header class="row page-bar">
    <button v-if="mobile" class="round page-back" :aria-label="t('返回')" @click="back">
      <ChevronLeft />
    </button>
    <h3><slot /></h3>
    <details v-if="$slots.menu" ref="menu" class="push page-menu" @keydown.esc="menu!.open = false">
      <summary class="round" :aria-label="t('更多操作')"><Ellipsis /></summary>
      <div class="panel pop" @click.capture="menu!.open = false"><slot name="menu" /></div>
    </details>
    <slot v-else name="actions" />
  </header>
</template>
