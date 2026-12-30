<script setup lang="ts">
  import { SvgIcon } from '@dawnim/laravel-admin/media'
  defineProps<{ icon: string }>()
</script>

<template>
  <SvgIcon
    :icon="icon === 'messages' ? 'ri:discuss-line' : icon || 'ri:hashtag'"
    aria-hidden="true"
  />
</template>
