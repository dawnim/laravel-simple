<script setup lang="ts">
  import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
  import { useRouter } from 'vue-router'
  import { Heart, MessageCircle, Bookmark, Share2, Quote, Pin, Lock, SquarePen, Trash2 } from 'lucide-vue-next'
  import { ImageGallery } from '@dawnim/laravel-admin/media'
  import {
    api,
    imageURLs,
    layout,
    mobile,
    notice,
    openImages,
    requireLogin,
    time,
    viewer,
    type Topic
  } from './forum'
  import Body from './Body.vue'
  import Avatar from './Avatar.vue'
  import BoardIcon from './BoardIcon.vue'
  const props = defineProps<{ topic: Topic; detail?: boolean }>()
  defineEmits<{ reply: [quote: boolean] }>()
  const router = useRouter()
  const excerpt = ref<HTMLElement>()
  const clipped = ref(false)
  const size = new ResizeObserver(() => {
    if (!expanded.value && excerpt.value)
      clipped.value = excerpt.value.scrollHeight > excerpt.value.clientHeight + 1
  })
  onMounted(() => {
    if (excerpt.value && !props.detail && !props.topic.title) size.observe(excerpt.value)
  })
  onBeforeUnmount(() => size.disconnect())
  const expanded = ref(false),
    busy = ref(false)
  const url = computed(() => '/t/' + props.topic.id)
  const photos = computed(() => imageURLs('topics', props.topic))
  async function toggle(action: 'like' | 'favorite') {
    if (!requireLogin() || busy.value) return
    const t = props.topic
    busy.value = true
    try {
      const on = action === 'like' ? t.liked : t.favorited
      Object.assign(t, await api('/topics/' + t.id + '/' + action, on ? 'DELETE' : 'PUT'))
    } finally {
      busy.value = false
    }
  }
  async function remove() {
    if (!confirm('删除后将不再展示本主题及回复，确定删除吗？')) return
    await api('/topics/' + props.topic.id, 'DELETE')
    router.replace('/')
  }
  async function copy() {
    await navigator.clipboard.writeText(location.origin + url.value)
    notice('链接已复制')
  }
</script>
<template>
  <article class="story" :class="{ detail, illustrated: photos.length && !detail }">
    <header class="row">
      <div class="row byline">
        <RouterLink :to="'/u/' + topic.author.id" class="row author">
          <Avatar :user="topic.author" />
          {{ topic.author.name }}
        </RouterLink>
        <RouterLink class="badge" :to="{ path: '/', query: { board_id: topic.board_id } }">
          <BoardIcon :icon="topic.board_icon" />
          {{ topic.board_name }}
        </RouterLink>
        <time>{{ time(topic.created_at) }}</time>
        <span v-if="topic.region" class="region">{{ topic.region }}</span>
        <Pin v-if="topic.pinned_at" class="accent" aria-label="置顶" />
        <Lock v-if="topic.locked_at" aria-label="已锁定" />
      </div>
      <div v-if="detail && topic.author.id === viewer?.id" class="push post-tools">
        <RouterLink v-if="!topic.locked_at" class="round" title="编辑" :to="'/compose?edit=' + topic.id">
          <SquarePen />
        </RouterLink>
        <button class="round" title="删除" aria-label="删除" @click="remove"><Trash2 class="danger" /></button>
      </div>
    </header>
    <div class="story-body">
      <RouterLink v-if="!topic.title && !topic.text && !detail && !mobile" :to="url" class="photo-summary">
        分享了 {{ photos.length }} 张照片
      </RouterLink>
      <h2 v-if="topic.title">
        <RouterLink :to="url">{{ topic.title }}</RouterLink>
      </h2>
      <Body
        v-if="detail && topic.title"
        :text="topic.content || ''"
        markdown
        :mentions="topic.mentions || {}"
        :attachmentURL="(id) => '/api/bbs/topics/' + topic.id + '/attachments/' + id"
      />
      <template v-else-if="topic.text">
        <div ref="excerpt" :class="{ excerpt: !detail && !expanded }" @click="!detail && router.push(url)">
          <Body :text="topic.text" :mentions="topic.mentions || {}" />
        </div>
        <button v-if="clipped" class="more" @click="expanded = !expanded">
          {{ expanded ? '收起' : '展开全文' }}
        </button>
      </template>
    </div>
    <ImageGallery
      v-if="photos.length && !(detail && topic.title)"
      :images="photos.map((p) => p + '?thumb=1')"
      :mode="layout"
      @select="openImages(photos, $event)"
    />
    <footer class="row actions">
      <button :class="{ liked: topic.liked }" title="点赞" @click="toggle('like')">
        <Heart :fill="topic.liked ? 'currentColor' : 'none'" />
        {{ topic.like_count || '点赞' }}
      </button>
      <button
        title="回复"
        @click="detail && !topic.locked_at ? $emit('reply', false) : router.push(url + '#replies')"
      >
        <MessageCircle />
        {{ topic.reply_count || '回复' }}
      </button>
      <button :class="{ accent: topic.favorited }" title="收藏" @click="toggle('favorite')">
        <Bookmark :fill="topic.favorited ? 'currentColor' : 'none'" />
        {{ topic.favorite_count || '收藏' }}
      </button>
      <button v-if="detail && !topic.locked_at" @click="$emit('reply', true)">
        <Quote />
        引用
      </button>
      <button class="push" title="复制链接" @click="copy"><Share2 /></button>
    </footer>
  </article>
</template>
