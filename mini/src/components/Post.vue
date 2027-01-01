<script setup lang="ts">
  import { ref } from 'vue'
  import Taro from '@tarojs/taro'
  import type { Topic } from '../../../resources/js/types'
  import TopicActions from '../../../resources/js/components/TopicActions.vue'
  import { auth, bbs, t, time } from '../forum'
  import Avatar from './Avatar.vue'
  import Gallery from './Gallery.vue'
  import Glyph from './Icon.vue'
  import Markdown from './Markdown.vue'

  const props = defineProps<{ topic: Topic; full?: boolean }>()
  const emit = defineEmits<{ reply: [] }>()
  const busy = ref(false)
  function open(reply = false) {
    if (!props.full)
      Taro.navigateTo({ url: '/pages/topic?id=' + props.topic.id + (reply ? '&write=1' : '') })
    else if (reply) emit('reply')
  }
  async function react(action: 'like' | 'favorite') {
    if (!auth() || busy.value) return
    busy.value = true
    try {
      await bbs.react(props.topic, action)
    } finally {
      busy.value = false
    }
  }
</script>
<template>
  <view class="card post" :class="{ article: topic.title }">
    <view class="row byline">
      <view
        class="row grow"
        @tap="Taro.navigateTo({ url: '/pages/profile?user=' + topic.author.unique_id })"
      >
        <Avatar :user="topic.author" />
        <view class="grow">
          <view class="name ellipsis">{{ topic.author.name }}</view>
          <view class="muted small ellipsis">
            {{ time(topic.created_at)
            }}{{ topic.place || topic.region ? ' · ' + (topic.place || topic.region) : '' }}
          </view>
        </view>
      </view>
      <text v-if="topic.pinned_at" class="tag">{{ t('置顶') }}</text>
      <text v-if="topic.locked_at" class="tag">{{ t('已锁定') }}</text>
      <view class="row board-tag brand small">
        <Glyph :name="topic.board_icon" :size="14" color="brand" />
        <text class="ellipsis">{{ t(topic.board_name) }}</text>
      </view>
      <slot />
    </view>
    <view @tap="open()" class="post-content">
      <view v-if="topic.title" class="post-title">{{ topic.title }}</view>
      <Markdown
        v-if="full && topic.content"
        :content="topic.content"
        :base="'/topics/' + topic.id"
      />
      <view
        v-else
        class="paragraph"
        :class="{ clip: !full, summary: topic.title }"
        :user-select="full"
      >
        {{ topic.text }}
      </view>
    </view>
    <Gallery
      v-if="topic.image_ids?.length && !(full && topic.content)"
      :base="'/topics/' + topic.id"
      :ids="topic.image_ids"
    />
    <TopicActions
      :topic="topic"
      :busy="busy"
      :labels="[t('点赞'), t('收藏'), t('回复'), t('阅读量')]"
      @like="react('like')"
      @favorite="react('favorite')"
      @reply="open(true)"
    >
      <template #like>
        <Glyph name="heart" :size="17" :color="topic.liked ? '#e06a70' : ''" />
      </template>
      <template #favorite>
        <Glyph name="bookmark" :size="17" :color="topic.favorited ? 'brand' : ''" />
      </template>
      <template #reply><Glyph name="chat" :size="17" /></template>
      <template #views><Glyph name="eye" :size="17" /></template>
      <template v-if="full" #share>
        <button class="share" open-type="share" :aria-label="t('分享')">
          <Glyph name="share" :size="17" />
        </button>
      </template>
    </TopicActions>
  </view>
</template>
<style>
  .post {
    padding-bottom: 9px;
  }
  .byline {
    margin-bottom: 13px;
  }
  .article .photos-1 {
    aspect-ratio: 1.9;
  }
  .post-title {
    font-size: 18px;
    font-weight: 650;
    margin: 0 0 5px;
  }
  .board-tag {
    max-width: 34%;
    gap: 4px;
  }
  .clip {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 5;
    overflow: hidden;
  }
  .summary {
    font-size: 14px;
    color: var(--muted);
    -webkit-line-clamp: 3;
  }
  .actions {
    margin-top: 11px;
    justify-content: space-between;
    gap: 4px;
    color: var(--muted);
    font-size: 12px;
  }
  .actions button,
  .actions .views {
    display: flex;
    align-items: center;
    gap: 4px;
    height: 32px;
    line-height: 32px;
  }
  .actions .views {
    margin-left: 0;
  }
  .actions .liked {
    color: #e06a70;
  }
  .actions .accent {
    color: var(--brand);
  }
</style>
