<script setup lang="ts">
import { useTemplateRef, watchPostEffect } from 'vue'
import { useData } from 'vitepress'
import { renderDiagram } from '@dawnim/laravel-admin/diagram'
import '@dawnim/laravel-admin/diagram.css'

const props = defineProps<{ source: string }>()
const { lang } = useData()
const diagram = useTemplateRef<HTMLDivElement>('diagram')

watchPostEffect(async () => {
  const element = diagram.value
  if (!element) return
  const source = decodeURIComponent(props.source)
  const locale = lang.value.startsWith('zh') ? 'zh' : 'en'
  const { default: mermaid } = await import('mermaid')
  await renderDiagram(element, source, mermaid, locale)
})
</script>

<template>
  <div class="docs-mermaid">
    <div :key="source" ref="diagram" />
  </div>
</template>
