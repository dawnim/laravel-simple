<script setup lang="ts">
  import type { Topic } from '../types'
  withDefaults(defineProps<{ topic: Topic; busy?: boolean; labels?: string[] }>(), {
    labels: () => ['点赞', '收藏', '回复', '阅读量']
  })
  defineEmits<{ like: []; favorite: []; reply: [] }>()
</script>

<template>
  <footer class="row actions">
    <button
      :class="{ liked: topic.liked }"
      :title="labels[0]"
      :aria-label="labels[0]"
      :aria-pressed="topic.liked"
      :disabled="busy"
      @click.stop="$emit('like')"
    >
      <slot name="like">{{ topic.liked ? '♥' : '♡' }}</slot>
      {{ topic.like_count || labels[0] }}
    </button>
    <button :title="labels[2]" :aria-label="labels[2]" @click.stop="$emit('reply')">
      <slot name="reply" />
      {{ topic.reply_count || labels[2] }}
    </button>
    <button
      :class="{ accent: topic.favorited }"
      :title="labels[1]"
      :aria-label="labels[1]"
      :aria-pressed="topic.favorited"
      :disabled="busy"
      @click.stop="$emit('favorite')"
    >
      <slot name="favorite">{{ topic.favorited ? '★' : '☆' }}</slot>
      {{ topic.favorite_count || labels[1] }}
    </button>
    <slot name="quote" />
    <span class="row push views" :title="labels[3]">
      <slot name="views">{{ labels[3] }}</slot>
      {{ topic.view_count }}
    </span>
    <slot name="share" />
  </footer>
</template>
