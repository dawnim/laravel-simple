<script setup lang="ts">
  import { computed, onScopeDispose, ref, watch } from 'vue'
  import Taro, { useDidHide, useDidShow, useRouter, useShareAppMessage } from '@tarojs/taro'
  import type { Page, Reply, Topic } from '../../../resources/js/types'
  import { createSubmission } from '../../../resources/js/api/submission'
  import {
    auth,
    ban,
    bbs,
    colors,
    forgetTopic,
    moderator,
    notice,
    refreshUnread,
    t,
    theme,
    time,
    token,
    unavailable,
    usePage,
    useRecent,
    viewer
  } from '../forum'
  import { topicsChanged } from '../realtime'
  import Avatar from '../components/Avatar.vue'
  import Composer from '../components/Composer.vue'
  import Gallery from '../components/Gallery.vue'
  import Glyph from '../components/Icon.vue'
  import Markdown from '../components/Markdown.vue'
  import Post from '../components/Post.vue'

  const params = useRouter().params
  const id = Number(params.id)
  const topic = useRecent<Topic>('topic:' + id)
  usePage(() => t(topic.value?.board_name || '青屿社区'))
  const replies = useRecent<Page<Reply> & { desc: boolean; authorOnly: boolean }>('replies:' + id)
  const error = ref('')
  const desc = ref(!!replies.value?.desc)
  const authorOnly = ref(!params.reply && !!replies.value?.authorOnly)
  const writing = ref<'keyboard' | 'emoji'>()
  const sending = ref(false)
  const uploading = ref(false)
  const edit = ref<Reply>()
  const target = ref<Reply>()
  const quote = ref(false)
  const content = ref('')
  const images = ref<number[]>([])
  const locked = computed(() => !!topic.value?.locked_at)
  const requestId = createSubmission()
  let active = false
  let viewed = false
  let revision = 0
  let seq = 0
  useShareAppMessage(() => ({
    title: topic.value?.title || topic.value?.text || t('青屿社区'),
    path: '/pages/topic?id=' + id
  }))
  async function load(page = 1, around = 0): Promise<void> {
    const task = ++seq
    const query =
      'page=' +
      page +
      '&order=' +
      (desc.value ? 'desc' : 'asc') +
      (authorOnly.value ? '&author_only=1' : '') +
      (around ? '&around_id=' + around : '')
    let data
    try {
      data = await bbs.replies(id, query)
    } catch (e) {
      if (task !== seq) return
      if (around && (e as { status?: number }).status === 404) {
        notice('该回复已不可见')
        return load()
      }
      if (unavailable(e)) return clearTopic(e)
      throw e
    }
    if (task !== seq) return
    replies.value = { ...data, desc: desc.value, authorOnly: authorOnly.value }
    if (around)
      Taro.nextTick(() => Taro.pageScrollTo({ selector: '#reply-' + around, duration: 240 }))
  }
  function clearTopic(e: unknown) {
    revision++
    seq++
    topic.value = replies.value = writing.value = undefined
    error.value = (e as Error).message
  }
  async function refresh() {
    if (!active) return
    const task = ++revision
    const initial = !viewed
    try {
      const data = await bbs.topic(id, viewed)
      if (task !== revision) return
      viewed = true
      topic.value = data
      error.value = ''
      await load(replies.value?.page, initial ? Number(params.reply || 0) : 0)
      if (task === revision && initial && params.write && !writing.value) reply()
    } catch (e) {
      if (task !== revision) return
      if (unavailable(e)) return clearTopic(e)
      if (topic.value) notice((e as Error).message)
      else error.value = (e as Error).message
    }
  }
  useDidShow(() => {
    active = true
    return refresh()
  })
  function leave() {
    active = false
    revision++
    seq++
  }
  useDidHide(leave)
  onScopeDispose(leave)
  watch(token, () => {
    writing.value = edit.value = target.value = undefined
    content.value = ''
    images.value = []
  })
  watch(topicsChanged, (ids) => {
    if (viewed && !sending.value && (ids.has(0) || ids.has(id))) return refresh()
  })
  function reply(item?: Reply, mode = 'reply') {
    if (!auth()) return
    if (locked.value && !(mode === 'edit' && moderator.value)) return notice('主题已锁定')
    edit.value = mode === 'edit' ? item : undefined
    target.value = edit.value ? undefined : item
    quote.value = mode === 'quote'
    content.value = edit.value?.content || ''
    images.value = edit.value?.image_ids.filter((i) => !edit.value!.inline_ids?.includes(i)) || []
    writing.value = mode === 'emoji' ? 'emoji' : 'keyboard'
  }
  async function send() {
    const data = {
      content: content.value,
      image_ids: images.value,
      reply_to_id: edit.value?.reply_to_id || target.value?.id,
      is_quote: edit.value?.is_quote ?? quote.value
    }
    sending.value = true
    try {
      const saved = await bbs.reply(id, { ...data, request_id: requestId(data) }, edit.value?.id)
      requestId.reset()
      writing.value = undefined
      if (!edit.value) topic.value!.reply_count++
      authorOnly.value = false
      await load(1, saved.id)
      notice('已发布')
      if (!edit.value) await refreshUnread()
    } finally {
      sending.value = false
    }
  }
  async function manage(item?: Reply) {
    const author = item?.author || topic.value!.author
    const items = moderator.value || !locked.value ? ['编辑', '删除'] : ['删除']
    if (moderator.value && !author.moderator && author.unique_id !== viewer.value?.unique_id)
      items.push('封禁用户')
    const { tapIndex } = await Taro.showActionSheet({ itemList: items.map((label) => t(label)) })
    if (items[tapIndex] === '封禁用户') return ban(author)
    if (items[tapIndex] === '编辑') {
      if (item) reply(item, 'edit')
      else Taro.navigateTo({ url: '/pages/publish?id=' + id })
      return
    }
    if (
      !(
        await Taro.showModal({
          title: t('删除'),
          content: t(item ? '确定删除这条回复吗？' : '删除后将不再展示本主题及回复，确定删除吗？')
        })
      ).confirm
    )
      return
    if (item) {
      await bbs.removeReply(item.id)
      forgetTopic(id)
      seq++
      replies.value = undefined
      await refresh()
    } else {
      await bbs.removeTopic(id)
      forgetTopic(id)
      leave()
      topic.value = replies.value = undefined
      if (Taro.getCurrentPages().length > 1) await Taro.navigateBack()
      else await Taro.switchTab({ url: '/pages/home' })
    }
  }
</script>
<template>
  <view class="screen pad has-nav" :class="theme" :style="colors">
    <view v-if="error" class="empty" @tap="refresh">{{ error }} · {{ t('重新加载') }}</view>
    <template v-else-if="topic">
      <Post :topic="topic" full @reply="reply()">
        <view
          v-if="moderator || viewer?.unique_id === topic.author.unique_id"
          id="manage"
          @tap="manage()"
        >
          <Glyph name="more-horizontal" />
        </view>
      </Post>
      <view class="card">
        <view class="row small">
          <text class="name grow">{{ t('回复 · :n', { n: topic.reply_count }) }}</text>
          <text :class="authorOnly ? 'brand' : 'muted'" @tap="((authorOnly = !authorOnly), load())">
            {{ t('只看楼主') }}
          </text>
          <text class="muted" @tap="((desc = !desc), load())">
            {{ t(desc ? '倒序' : '正序') }}
          </text>
        </view>
        <view v-if="replies && !replies.total" class="empty">
          {{ t(authorOnly ? '楼主还没有回复' : '还没有回复') }}
        </view>
        <view v-for="r in replies?.items" :key="r.id" :id="'reply-' + r.id" class="item">
          <view v-if="r.deleted_at" class="muted">{{ t('此回复已删除') }}</view>
          <template v-else>
            <view class="row" style="margin-bottom: 10px">
              <view
                class="row grow"
                @tap="Taro.navigateTo({ url: '/pages/profile?user=' + r.author.unique_id })"
              >
                <Avatar :user="r.author" :size="30" />
                <text class="name ellipsis">{{ r.author.name }}</text>
                <text v-if="r.author.unique_id === topic.author.unique_id" class="tag">{{
                  t('楼主')
                }}</text>
              </view>
              <text class="muted small">{{ time(r.created_at) }}</text>
              <view v-if="moderator || viewer?.unique_id === r.author.unique_id" @tap="manage(r)">
                <Glyph name="more-horizontal" />
              </view>
            </view>
            <view
              v-if="r.reply_to_id"
              class="quote small muted"
              @tap="r.quote && ((authorOnly = false), load(1, r.reply_to_id))"
            >
              {{
                r.quote ? '@' + r.quote.name + ' ' + (r.quote.content || '') : t('原内容已不可见')
              }}
            </view>
            <Markdown v-if="r.content" :content="r.content" :base="'/replies/' + r.id" />
            <Gallery
              v-if="r.image_ids?.length"
              :base="'/replies/' + r.id"
              :ids="r.image_ids.filter((i) => !r.inline_ids?.includes(i))"
            />
            <view v-if="!locked" class="row gap small muted" style="margin-top: 10px">
              <text @tap="reply(r)">{{ t('回复') }}</text>
              <text @tap="reply(r, 'quote')">{{ t('引用') }}</text>
            </view>
          </template>
        </view>
        <view v-if="replies" class="row between brand small">
          <text v-if="replies.page > 1" @tap="load(replies.page - 1)">{{ t('上一页') }}</text>
          <text
            v-if="replies.page * replies.per_page < replies.total"
            class="push"
            @tap="load(replies.page + 1)"
          >
            {{ t('下一页') }}
          </text>
        </view>
      </view>
      <view v-if="!writing" class="dock row">
        <button id="respond" class="grow field muted row" @tap="reply()">
          <text class="ellipsis">
            {{ t(locked ? '主题已锁定' : token ? '说点什么吧…' : '登录后回复') }}
          </text>
        </button>
        <button
          v-if="!locked"
          id="reply-emoji"
          class="round"
          :aria-label="t('表情')"
          @tap="reply(undefined, 'emoji')"
        >
          <Glyph name="smile" :size="23" />
        </button>
      </view>
      <view v-else class="overlay">
        <view class="sheet" style="padding-bottom: 0">
          <view class="row" style="margin-bottom: 16px">
            <button class="round" :aria-label="t('收起回复')" @tap="writing = undefined">
              <Glyph name="close" :size="16" />
            </button>
            <text class="name grow ellipsis">
              {{
                edit
                  ? t('编辑回复')
                  : target
                    ? t('回复 {name}', { name: target.author.name })
                    : t('回复主题')
              }}
            </text>
            <button
              id="send"
              class="primary"
              :disabled="sending || uploading || (!content.trim() && !images.length)"
              @tap="send"
            >
              {{ t('提交回复') }}
            </button>
          </view>
          <Composer
            v-model="content"
            v-model:busy="uploading"
            v-model:ids="images"
            :reply="writing"
            :base="edit ? '/replies/' + edit.id : ''"
            :existing="edit?.image_ids"
            :moderating="!!edit && edit.author.unique_id !== viewer?.unique_id"
          />
        </view>
      </view>
    </template>
    <view v-else class="card">
      <view class="skeleton" style="width: 50%" />
      <view class="skeleton" />
      <view class="skeleton" style="height: 240px" />
    </view>
  </view>
</template>
<style>
  #respond {
    border-radius: 22px;
    padding: 0 16px;
    font-size: 14px;
  }
  #reply-emoji {
    background: transparent;
  }
  .quote {
    padding: 8px 10px;
    background: var(--wash);
    border-left: 3px solid var(--weak);
    border-radius: 4px;
    margin-bottom: 8px;
  }
</style>
