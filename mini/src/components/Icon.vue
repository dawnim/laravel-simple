<script setup lang="ts">
  import { computed } from 'vue'
  import { colors, theme } from '../forum'

  declare const __ICONS__: Record<string, string>
  const props = defineProps<{ name: string; size?: number; color?: string }>()
  const icons = __ICONS__
  const src = computed(() => {
    const color =
      props.color === 'brand'
        ? colors.value['--brand']
        : props.color || (theme.value === 'dark' ? '#9baeb2' : '#76858a')
    const icon = icons[props.name === 'messages' ? 'ri:discuss-line' : props.name] || icons.hash
    return (
      'data:image/svg+xml,' +
      encodeURIComponent(
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" color="' +
          color +
          '">' +
          icon +
          '</svg>'
      )
    )
  })
</script>
<template>
  <image
    class="icon"
    :src="src"
    :style="{ width: (size || 20) + 'px', height: (size || 20) + 'px', flexShrink: 0 }"
  />
</template>
