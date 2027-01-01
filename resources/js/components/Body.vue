<script setup lang="ts">
  import { computed, ref, watchPostEffect } from 'vue'
  import { md, loadMarkdown } from '../composables/markdown'
  import { useRouter } from 'vue-router'

  import { editorLocale as locale, t } from '../i18n'
  import { openImages } from '../forum'
  import { type Profile } from '../types'
  const props = defineProps<{
    text: string
    markdown?: boolean
    mentions?: Record<string, Profile>
    attachmentURL?: (id: number) => string
  }>()
  const root = ref<HTMLElement>()
  const router = useRouter()
  const link = (name: string) =>
    props.mentions
      ? props.mentions[name]
        ? '/u/' + props.mentions[name].unique_id
        : ''
      : '/u/@' + name
  if (props.markdown) loadMarkdown()
  const body = computed(
    () =>
      md.value?.renderMarkdown(props.text, {
        mentionURL: link,
        attachmentURL: props.attachmentURL
      }) || ''
  )
  const parts = computed(() => props.text.split(/(?<![\w@\\])(@[a-z][a-z0-9_]{0,29})(?!\w)/g))
  watchPostEffect(() => {
    if (body.value && root.value) md.value!.enhanceMarkdown(root.value, locale.value)
  })
  function select(event: MouseEvent) {
    const el = event.target as HTMLElement
    if (el.matches('a.md-mention')) {
      event.preventDefault()
      router.push(el.getAttribute('href')!)
    }
    if (el instanceof HTMLImageElement && !el.closest('a')) {
      const photos = root.value!.querySelectorAll<HTMLImageElement>('img:not(a img)')
      const images = [...new Set(Array.from(photos, (img) => img.src))]
      openImages(images, images.indexOf(el.src))
    }
  }
</script>
<template>
  <div v-if="markdown && !md" class="skeleton" role="status" :aria-label="t('正在加载…')">
    <i /><i />
  </div>
  <div
    v-else-if="markdown"
    :key="locale + body"
    class="markdown-body"
    ref="root"
    @click="select"
    v-html="body"
  />
  <div v-else class="plain">
    <template v-for="(part, i) in parts" :key="i">
      <RouterLink v-if="i % 2 && link(part.slice(1))" :to="link(part.slice(1))" @click.stop>
        {{ part }}
      </RouterLink>
      <template v-else>{{ part }}</template>
    </template>
  </div>
</template>
