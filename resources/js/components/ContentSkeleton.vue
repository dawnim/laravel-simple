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

<style scoped>
  i {
    display: block;
    height: 12px;
    width: 28%;
    border-radius: 5px;
    background: var(--line);
  }
  .avatar {
    width: 34px;
    height: 34px;
    border-radius: 50%;
  }
  .story header {
    align-items: center;
  }
  .preview {
    padding: 14px 16px;
  }
  .preview i:last-child {
    width: 55%;
  }
  .story-body i {
    width: 94%;
    margin-block: 8px;
  }
  .story-body i + i {
    width: 68%;
    margin-top: 12px;
  }
  .preview:nth-child(even) i:last-child,
  .story:nth-child(even) .story-body i:last-child {
    width: 42%;
  }
  .actions i {
    width: 38px;
    height: 10px;
  }
  @media (prefers-reduced-motion: no-preference) {
    .skeleton > div {
      animation: breathe 1s ease-in-out infinite alternate;
    }
    @keyframes breathe {
      to {
        opacity: 0.42;
      }
    }
  }
</style>
