<script setup lang="ts">
  import { attachmentPath } from '../api/community'
  import TopicActions from './TopicActions.vue'
  import { device, site } from '../platform'
  import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
  import { useRouter } from 'vue-router'
  import {
    Heart,
    MessageCircle,
    Bookmark,
    Eye,
    Share2,
    Quote,
    Pin,
    Lock,
    MapPin,
    SquarePen,
    Ban,
    Trash2
  } from 'lucide-vue-next'
  import { ImageGallery } from '@dawnim/laravel-admin/media'
  import { editorLocale as locale, t } from '../i18n'
  import {
    boardName,
    moderator,
    ban,
    confirmAction,
    imageURLs,
    galleryMode,
    mobile,
    notice,
    openImages,
    time
  } from '../forum'
  import { requireLogin, viewer } from '../session'
  import { type Topic } from '../types'
  import { bbs } from '../api/request'
  import { topicChange } from '../live'
  import Body from './Body.vue'
  import Avatar from './Avatar.vue'
  import BoardIcon from './BoardIcon.vue'
  import PageBar from './PageBar.vue'
  const props = defineProps<{ topic: Topic; detail?: boolean; syncing?: boolean }>()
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
    const { topic } = props
    busy.value = true
    try {
      await bbs.react(topic, action)
    } finally {
      busy.value = false
    }
  }
  async function remove() {
    if (!(await confirmAction(t('删除后将不再展示本主题及回复，确定删除吗？')))) return
    await bbs.removeTopic(props.topic.id)
    topicChange.value = { id: props.topic.id, removed: true }
    router.replace('/')
  }
  async function copy() {
    const link = site + url.value
    if (device.app) return device.app.share(link)
    await navigator.clipboard.writeText(link)
    notice(t('链接已复制'))
  }
</script>
<template>
  <PageBar v-if="mobile && detail" :fallback="'/?board_id=' + topic.board_id">
    <RouterLink :to="{ path: '/', query: { board_id: topic.board_id } }">
      {{ boardName(topic.board_name) }}
    </RouterLink>
    <template #menu>
      <button @click="copy"> <Share2 />{{ t(device.app ? '分享' : '复制链接') }} </button>
      <div id="topic-tools" />
    </template>
  </PageBar>
  <article class="story" :class="{ detail, panel: detail, illustrated: photos.length && !detail }">
    <header class="row">
      <div class="row byline">
        <RouterLink :to="'/u/' + topic.author.unique_id" class="row author">
          <Avatar :user="topic.author" />
          <span class="author-name">{{ topic.author.name }}</span>
        </RouterLink>
        <RouterLink
          v-if="!detail || !mobile"
          class="badge"
          :to="{ path: '/', query: { board_id: topic.board_id } }"
        >
          <BoardIcon :icon="topic.board_icon" />
          <span>{{ boardName(topic.board_name) }}</span>
        </RouterLink>
        <time>{{ time(topic.created_at) }}</time>
        <span v-if="topic.place" class="region place" :title="t('标记地点')">
          <MapPin />{{ topic.place }}
        </span>
        <span v-else-if="topic.region" class="region"><MapPin />{{ topic.region }}</span>
        <Pin v-if="topic.pinned_at" class="accent" role="img" :aria-label="t('置顶')" />
        <Lock v-if="topic.locked_at" role="img" :aria-label="t('已锁定')" />
      </div>
      <Teleport
        v-if="detail && (moderator || topic.author.unique_id === viewer?.unique_id)"
        :key="mobile ? 'menu' : 'inline'"
        defer
        to="#topic-tools"
        :disabled="!mobile"
      >
        <div class="push post-tools">
          <RouterLink
            v-if="moderator || !topic.locked_at"
            :class="{ round: !mobile }"
            :title="t('编辑')"
            :aria-label="t('编辑')"
            :to="'/compose?edit=' + topic.id"
          >
            <SquarePen /><template v-if="mobile">{{ t('编辑') }}</template>
          </RouterLink>
          <button
            :class="{ round: !mobile }"
            :title="t('删除')"
            :aria-label="t('删除')"
            @click="remove"
          >
            <Trash2 class="danger" /><template v-if="mobile">{{ t('删除') }}</template>
          </button>
          <button
            v-if="
              moderator && !topic.author.moderator && topic.author.unique_id !== viewer?.unique_id
            "
            :class="{ round: !mobile }"
            :title="t('封禁用户')"
            :aria-label="t('封禁用户')"
            @click="ban(topic.author)"
          >
            <Ban class="danger" /><template v-if="mobile">{{ t('封禁用户') }}</template>
          </button>
        </div>
      </Teleport>
    </header>
    <div class="story-body">
      <RouterLink
        v-if="!topic.title && !topic.text && !detail && !mobile"
        :to="url"
        class="photo-summary"
      >
        {{ t(photos.length === 1 ? '分享了 1 张照片' : '分享了 :n 张照片', { n: photos.length }) }}
      </RouterLink>
      <h1 v-if="detail && topic.title">{{ topic.title }}</h1>
      <h2 v-else-if="topic.title">
        <RouterLink :to="url">{{ topic.title }}</RouterLink>
      </h2>
      <Body
        v-if="detail && topic.title"
        :text="topic.content || ''"
        markdown
        :mentions="topic.mentions || {}"
        :attachmentURL="(id) => site + attachmentPath('/topics/' + topic.id, id)"
      />
      <template v-else-if="topic.text">
        <div
          ref="excerpt"
          :class="{ excerpt: !detail && !expanded }"
          @click="!detail && router.push(url)"
        >
          <Body :text="topic.text" :mentions="topic.mentions || {}" />
        </div>
        <button v-if="clipped" class="more" @click="expanded = !expanded">
          {{ t(expanded ? '收起' : '展开全文') }}
        </button>
      </template>
    </div>
    <ImageGallery
      v-if="photos.length && !(detail && topic.title)"
      :locale="locale"
      :images="photos.map((p) => p + '?thumb=1')"
      :mode="galleryMode"
      @select="openImages(photos, $event)"
    />
    <TopicActions
      :topic="topic"
      :busy="syncing || busy"
      :labels="[t('点赞'), t('收藏'), t('回复'), t('阅读量')]"
      @like="toggle('like')"
      @favorite="toggle('favorite')"
      @reply="detail && !topic.locked_at ? $emit('reply', false) : router.push(url + '#replies')"
    >
      <template #like><Heart :fill="topic.liked ? 'currentColor' : 'none'" /></template>
      <template #reply><MessageCircle /></template>
      <template #favorite><Bookmark :fill="topic.favorited ? 'currentColor' : 'none'" /></template>
      <template #quote>
        <button v-if="detail && !topic.locked_at" @click="$emit('reply', true)">
          <Quote /> {{ t('引用') }}
        </button>
      </template>
      <template #views><Eye role="img" :aria-label="t('阅读量')" /></template>
      <template v-if="!detail || !mobile" #share>
        <button
          :title="t(device.app ? '分享' : '复制链接')"
          :aria-label="t(device.app ? '分享' : '复制链接')"
          @click="copy"
        >
          <Share2 />
        </button>
      </template>
    </TopicActions>
  </article>
</template>
