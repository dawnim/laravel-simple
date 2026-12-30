<script setup lang="ts">
  import { t } from '../i18n'
  defineProps<{ count?: number; compact?: boolean }>()
</script>

<template>
  <div class="skeleton" role="status" :aria-label="t('正在加载…')">
    <template v-for="n in count || 1" :key="n">
      <div v-if="compact" class="row preview"><i class="avatar" /><i /></div>
      <div v-else class="story">
        <header class="row"><i class="avatar" /><i /></header>
        <div class="story-body"><i /><i /></div>
        <div class="row actions"><i /><i /><i /></div>
      </div>
    </template>
  </div>
</template>
